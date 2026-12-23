package room

import (
	"bytes"
	"encoding/json"
	ws "github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/valyala/fasthttp"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func decode(b []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return utf8.Valid(b) && d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (h *Hub) App(origin string) *fiber.App {
	app := fiber.New(fiber.Config{BodyLimit: 2048, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second})
	app.Get("/api/health", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Use(limiter.New(limiter.Config{Max: 100, Expiration: time.Minute, LimitReached: func(c fiber.Ctx) error { return c.Status(429).JSON(fiber.Map{"Error": "limit"}) }}))
	app.Use(func(c fiber.Ctx) error {
		o := c.Get("Origin")
		if o != "" || c.Path() == "/ws" {
			ok := o == "http://"+c.Get("Host") || o == "https://"+c.Get("Host")
			if origin != "" {
				ok = o == origin
			}
			if !ok {
				return c.SendStatus(403)
			}
		}
		return c.Next()
	})
	register := func(c fiber.Ctx) error {
		var in struct {
			Name, Mode string
			Bots       int
		}
		fail := func(s string) error { return c.Status(400).JSON(fiber.Map{"Error": s}) }
		if !strings.HasPrefix(c.Get("Content-Type"), "application/json") || !decode(c.Body(), &in) {
			return fail("invalid")
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || utf8.RuneCountInString(in.Name) > 20 || strings.IndexFunc(in.Name, unicode.IsControl) >= 0 {
			return fail("invalid")
		}
		code := strings.ToUpper(c.Params("code"))
		var token string
		if code == "" {
			if !(in.Mode == "ai" && in.Bots >= 1 && in.Bots <= 4 || (in.Mode == "online" || in.Mode == "solo") && in.Bots == 0) {
				return fail("invalid")
			}
			code, token = h.create(in.Mode, in.Name, in.Bots)
		} else {
			r := h.lookup(code)
			if r == nil {
				return fail("missing")
			}
			var err string
			token, err = r.join(in.Name)
			if err != "" {
				return fail(err)
			}
		}
		c.Set("Cache-Control", "no-store")
		return c.JSON(fiber.Map{"Code": code, "Token": token})
	}
	app.Post("/api/rooms", register)
	app.Post("/api/rooms/:code/join", register)
	up := ws.FastHTTPUpgrader{CheckOrigin: func(_ *fasthttp.RequestCtx) bool { return true }}
	app.Get("/ws", func(c fiber.Ctx) error { return up.Upgrade(c.RequestCtx(), h.socket) })
	return app
}
func (h *Hub) socket(c *ws.Conn) {
	defer c.Close()
	c.SetReadLimit(2048)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	var auth struct{ Code, Token string }
	_, b, e := c.ReadMessage()
	if e != nil || !decode(b, &auth) {
		return
	}
	r := h.lookup(auth.Code)
	if r == nil {
		c.WriteJSON(fiber.Map{"Error": "missing"})
		return
	}
	r.Lock()
	m := r.find(auth.Token)
	if r.closed || m == nil || m.Bot {
		r.Unlock()
		c.WriteJSON(fiber.Map{"Error": "session"})
		return
	}
	if m.link != nil {
		close(m.link.revoke)
	}
	l := &link{revoke: make(chan struct{}), out: make(chan []byte, 32), done: make(chan struct{})}
	m.link = l
	m.Online = true
	r.publish()
	r.Unlock()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer c.Close()
		ping := time.NewTicker(15 * time.Second)
		defer ping.Stop()
		for {
			select {
			case <-l.done:
				return
			case <-l.revoke:
				c.SetWriteDeadline(time.Now().Add(time.Second))
				c.WriteJSON(fiber.Map{"Error": "session"})
				return
			case msg := <-l.out:
				c.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if c.WriteMessage(ws.TextMessage, msg) != nil {
					return
				}
			case <-ping.C:
				if c.WriteControl(ws.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
					return
				}
			}
		}
	}()
	defer func() {
		l.stop()
		<-finished
		r.Lock()
		defer r.Unlock()
		if m.link == l {
			m.link = nil
			m.Online = false
			m.offlineSince = time.Now()
			if r.g == nil {
				m.Ready = false
			}
			r.publish()
		}
	}()
	renew := func(string) error { return c.SetReadDeadline(time.Now().Add(45 * time.Second)) }
	renew("")
	c.SetPongHandler(renew)
	start := time.Now()
	count := 0
	for {
		typ, data, err := c.ReadMessage()
		if err != nil {
			return
		}
		if time.Since(start) >= time.Second {
			count = 0
			start = time.Now()
		}
		count++
		if count > 20 {
			return
		}
		var q Request
		if typ != ws.TextMessage || !decode(data, &q) || !validFields(data, q) {
			l.send(fiber.Map{"Error": "invalid"})
			continue
		}
		r.handle(m, l, q)
	}
}

// Distinguish a missing coordinate or null from a legitimate zero.
func validFields(data []byte, q Request) bool {
	var raw struct {
		ExpectedVersion *int
		Action          struct {
			Row, Col *int
			Amounts  []*int
		}
	}
	if json.Unmarshal(data, &raw) != nil || raw.ExpectedVersion == nil {
		return false
	}
	if q.Action.Type == "MINE" || q.Action.Type == "SURVEY" {
		return raw.Action.Row != nil && raw.Action.Col != nil
	}
	for _, n := range raw.Action.Amounts {
		if n == nil {
			return false
		}
	}
	return len(raw.Action.Amounts) <= 6
}
