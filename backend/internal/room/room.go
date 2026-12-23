package room

import (
	"crypto/rand"
	"encoding/json"
	"frontier/internal/game"
	"strings"
	"sync"
	"time"
)

type Request struct {
	RequestID       string
	ExpectedVersion int
	Action          game.Action
	Seconds         int
}
type Seat struct {
	Name               string
	Ready, Bot, Online bool
}
type member struct {
	Seat
	offlineSince time.Time
	token        string
	link         *link
	seen         map[string]bool
}
type Snapshot struct {
	Code, Mode            string
	Version, You, Seconds int
	Remaining             int64
	Seats                 []Seat
	Game                  *game.View
}
type link struct {
	revoke chan struct{}
	out    chan []byte
	done   chan struct{}
	once   sync.Once
}

func (l *link) stop() { l.once.Do(func() { close(l.done) }) }
func (l *link) send(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	select {
	case l.out <- b:
	default:
		l.stop()
	}
}

type room struct {
	sync.Mutex
	code, mode            string
	members               []*member
	g                     *game.Game
	version, seconds      int
	deadline, last, botAt time.Time
	delay                 time.Duration
	closed                bool
}

func (r *room) add(name string, bot bool) *member {
	m := &member{Seat: Seat{Name: name, Bot: bot, Online: bot}, offlineSince: time.Now(), token: rand.Text(), seen: map[string]bool{}}
	r.members = append(r.members, m)
	return m
}
func (r *room) find(token string) *member {
	for _, m := range r.members {
		if m.token == token {
			return m
		}
	}
	return nil
}
func (r *room) start() {
	var seed [32]byte
	rand.Read(seed[:])
	r.g = game.New(len(r.members), seed)
	r.reset(time.Now())
}
func (r *room) reset(now time.Time) {
	r.deadline = time.Time{}
	if !r.g.Over && r.mode != "solo" {
		r.deadline = now.Add(time.Duration(r.seconds) * time.Second)
	}
	r.botAt = now.Add(r.delay)
}
func (r *room) snapshot(i int) Snapshot {
	v := Snapshot{Code: r.code, Mode: r.mode, Version: r.version, You: i, Seconds: r.seconds}
	for _, m := range r.members {
		v.Seats = append(v.Seats, m.Seat)
	}
	if r.g != nil {
		x := r.g.View(i)
		v.Game = &x
	}
	if !r.deadline.IsZero() {
		v.Remaining = max(0, time.Until(r.deadline).Milliseconds())
	}
	return v
}

// All mutations and snapshot serialization are under the room mutex. Writers only see bytes.
func (r *room) publish() {
	r.version++
	r.last = time.Now()
	for i, m := range r.members {
		if m.link != nil {
			m.link.send(r.snapshot(i))
		}
	}
}
func (r *room) play(a game.Action) string {
	g := r.g
	round, id := g.Round, g.Active
	if err := g.Apply(id, a); err != "" {
		return err
	}
	now := time.Now()
	if g.Over || g.Round != round || g.Active != id {
		r.reset(now)
	} else {
		r.botAt = now.Add(r.delay)
	}
	return ""
}
func (r *room) expire(now time.Time) bool {
	if r.deadline.IsZero() || now.Before(r.deadline) {
		return false
	}
	r.g.Timeout()
	r.reset(now)
	r.publish()
	return true
}
func (r *room) act(m *member, q Request) string {
	if q.RequestID == "" || len(q.RequestID) > 64 || len(q.Action.Type) > 24 {
		return "invalid"
	}
	if m.seen[q.RequestID] {
		return "duplicate"
	}
	if q.ExpectedVersion != r.version {
		return "stale"
	}
	if len(m.seen) >= 4096 {
		return "limit"
	}
	m.seen[q.RequestID] = true
	host := r.members[0] == m
	typ := q.Action.Type
	if typ == "REMATCH" && r.g != nil && r.g.Over {
		if r.mode != "online" {
			r.start()
			return ""
		}
		r.g = nil
		for _, x := range r.members {
			x.Ready = false
		}
		return ""
	}
	if typ == "LEAVE" && (r.g == nil || r.g.Over || r.mode != "online") {
		if r.g != nil && r.mode == "online" {
			r.g = nil
			for _, x := range r.members {
				x.Ready = false
			}
		}
		for i, x := range r.members {
			if x == m {
				r.members = append(r.members[:i], r.members[i+1:]...)
				break
			}
		}
		if len(r.members) == 0 || r.mode != "online" {
			r.closed = true
		}
		return ""
	}
	if r.g != nil {
		if r.g.Over {
			return "over"
		}
		if r.members[r.g.Active] != m {
			return "turn"
		}
		return r.play(q.Action)
	}
	switch typ {
	case "READY":
		m.Ready = !m.Ready
	case "TIMER":
		if !host {
			return "host"
		}
		if q.Seconds != 30 && q.Seconds != 60 && q.Seconds != 90 && q.Seconds != 120 {
			return "invalid"
		}
		r.seconds = q.Seconds
		for _, x := range r.members {
			x.Ready = false
		}
	case "START":
		if !host {
			return "host"
		}
		if len(r.members) < 2 {
			return "ready"
		}
		for _, x := range r.members {
			if !x.Ready || !x.Online {
				return "ready"
			}
		}
		r.start()
	default:
		return "invalid"
	}
	return ""
}
func (r *room) handle(m *member, l *link, q Request) {
	r.Lock()
	defer r.Unlock()
	if r.closed || m.link != l {
		return
	}
	r.expire(time.Now())
	err := r.act(m, q)
	l.send(map[string]string{"RequestID": q.RequestID, "Error": err})
	if err == "" {
		if q.Action.Type == "LEAVE" {
			m.link = nil
		}
		r.publish()
	} else {
		for i, x := range r.members {
			if x == m {
				l.send(r.snapshot(i))
			}
		}
	}
}

type Hub struct {
	mu     sync.Mutex
	rooms  map[string]*room
	Delay  time.Duration
	Choose func(game.View) game.Action
}

func (h *Hub) lookup(code string) *room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[strings.ToUpper(code)]
}
func (h *Hub) create(mode, name string, bots int) (string, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms == nil {
		h.rooms = map[string]*room{}
	}
	var code string
	for {
		var buf [6]byte
		rand.Read(buf[:])
		for i, b := range buf {
			buf[i] = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"[b%32]
		}
		code = string(buf[:])
		if h.rooms[code] == nil {
			break
		}
	}
	r := &room{code: code, mode: mode, seconds: 60, last: time.Now(), delay: h.Delay}
	m := r.add(name, false)
	for i := 0; i < bots; i++ {
		r.add([]string{"Flint", "Jade", "Ruby", "Onyx"}[i], true)
	}
	if mode != "online" {
		r.start()
	}
	h.rooms[code] = r
	return code, m.token
}
func (r *room) join(name string) (string, string) {
	r.Lock()
	defer r.Unlock()
	if r.closed {
		return "", "missing"
	}
	if r.g != nil {
		return "", "started"
	}
	if len(r.members) >= 5 {
		return "", "full"
	}
	for _, m := range r.members {
		if strings.EqualFold(m.Name, name) {
			return "", "nameUsed"
		}
	}
	m := r.add(name, false)
	r.publish()
	return m.token, ""
}
func (h *Hub) Run(stop <-chan struct{}) {
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-tick.C:
			h.sweep(now)
		}
	}
}
func (h *Hub) sweep(now time.Time) {
	h.mu.Lock()
	rooms := make([]*room, 0, len(h.rooms))
	for _, r := range h.rooms {
		rooms = append(rooms, r)
	}
	h.mu.Unlock()
	for _, r := range rooms {
		r.Lock()
		ttl := 30 * time.Minute
		if r.g != nil {
			ttl = 15 * time.Minute
			if !r.g.Over {
				ttl = 24 * time.Hour
			}
		}
		// Lobby seats get a grace period for refresh and short network outages.
		if r.g == nil && !r.closed && now.Sub(r.last) <= ttl {
			old := len(r.members)
			for i := old - 1; i >= 0; i-- {
				m := r.members[i]
				if !m.Online && now.Sub(m.offlineSince) > 60*time.Second {
					r.members = append(r.members[:i], r.members[i+1:]...)
				}
			}
			if len(r.members) == 0 {
				r.closed = true
			} else if old != len(r.members) {
				r.publish()
			}
		}
		if r.closed || now.Sub(r.last) > ttl {
			r.closed = true
			for _, m := range r.members {
				if m.link != nil {
					m.link.stop()
				}
			}
			h.mu.Lock()
			if h.rooms[r.code] == r {
				delete(h.rooms, r.code)
			}
			h.mu.Unlock()
		} else if !r.expire(now) && r.g != nil && !r.g.Over && r.members[r.g.Active].Bot && !now.Before(r.botAt) {
			if r.play(h.Choose(r.g.View(r.g.Active))) != "" {
				r.play(game.Action{Type: "END_TURN"})
			}
			r.publish()
		}
		r.Unlock()
	}
}
