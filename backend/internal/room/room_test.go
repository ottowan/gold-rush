package room

import (
	"fmt"
	"frontier/internal/game"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	for _, n := range []int{2, 5} {
		h := Hub{}
		code, token := h.create("online", "A", 0)
		r := h.lookup(strings.ToLower(code))
		if r.find("bad") != nil || r.find(token) == nil {
			t.Fatal()
		}
		if _, err := r.join("a"); err != "nameUsed" {
			t.Fatal(err)
		}
		for i := 1; i < n; i++ {
			if _, err := r.join(fmt.Sprint(i)); err != "" {
				t.Fatal(err)
			}
		}
		if n == 5 {
			if _, err := r.join("X"); err != "full" {
				t.Fatal()
			}
		}
		send := func(i int, id, typ, want string) {
			q := Request{id, r.version, game.Action{Type: typ}, 0}
			if got := r.act(r.members[i], q); got != want {
				t.Fatalf("%s got %s want %s", typ, got, want)
			}
			if want == "" {
				r.publish()
			}
		}
		send(1, "a", "START", "host")
		send(0, "a", "START", "ready")
		for i, m := range r.members {
			m.Online = true
			send(i, "b", "READY", "")
		}
		send(0, "c", "START", "")
		send(0, "c", "START", "duplicate")
		if r.act(r.members[0], Request{RequestID: "x"}) != "stale" {
			t.Fatal()
		}
		if _, err := r.join("Z"); err != "started" {
			t.Fatal()
		}
		for i := 0; i < 8*n; i++ {
			send(r.g.Active, fmt.Sprint(i), "END_TURN", "")
		}
		if !r.g.Over {
			t.Fatal()
		}
		send(0, "again", "REMATCH", "")
		send(0, "start", "START", "ready")
		send(0, "bye", "LEAVE", "")
		if r.members[0].Name != "1" {
			t.Fatal()
		}
		h.sweep(time.Now().Add(time.Hour))
		if h.lookup(code) != nil {
			t.Fatal()
		}
	}
}
func TestTimeoutRace(t *testing.T) {
	h := Hub{}
	code, _ := h.create("online", "A", 0)
	r := h.lookup(code)
	r.join("B")
	r.start()
	id := r.g.Active
	m := r.members[id]
	l := &link{out: make(chan []byte, 8), done: make(chan struct{})}
	m.link = l
	q := Request{"x", r.version, game.Action{Type: "END_TURN"}, 0}
	r.deadline = time.Now()
	var w sync.WaitGroup
	w.Add(2)
	go func() { defer w.Done(); h.sweep(time.Now()) }()
	go func() { defer w.Done(); r.handle(m, l, q) }()
	w.Wait()
	if r.g.Active == id || r.g.Round != 1 || r.version != q.ExpectedVersion+1 {
		t.Fatal()
	}
}
func TestInvalidNumbers(t *testing.T) {
	for _, s := range []string{"null", "NaN", "1.5", "1e300"} {
		b := []byte(fmt.Sprintf(`{"ExpectedVersion":1,"Action":{"Type":"SELL","Amounts":[1,0,0,0,0,%s]}}`, s))
		var q Request
		if decode(b, &q) && validFields(b, q) {
			t.Fatal(s)
		}
	}
}
