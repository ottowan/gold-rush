package room

import (
	"encoding/json"
	"frontier/internal/game"
	ws "github.com/fasthttp/websocket"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSocketAuthority(t *testing.T) {
	h := Hub{}
	app := h.App("")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go app.Listener(listener)
	defer app.Shutdown()
	addr := listener.Addr().String()
	dial := func(origin string) (*ws.Conn, error) {
		c, _, err := ws.DefaultDialer.Dial("ws://"+addr+"/ws", http.Header{"Origin": []string{origin}})
		return c, err
	}
	if c, err := dial("http://unrelated.invalid"); err == nil {
		c.Close()
		t.Fatal("accepted wrong origin")
	}
	code, token := h.create("solo", "Miner", 0)
	connect := func() *ws.Conn {
		c, err := dial("http://" + addr)
		if err != nil {
			t.Fatal(err)
		}
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		if err := c.WriteJSON(map[string]string{"Code": code, "Token": token}); err != nil {
			t.Fatal(err)
		}
		return c
	}
	read := func(c *ws.Conn) Snapshot {
		_, b, err := c.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var s Snapshot
		if strings.Contains(string(b), token) || strings.Contains(strings.ToLower(string(b)), "seed") || json.Unmarshal(b, &s) != nil || s.Game == nil {
			t.Fatal("invalid snapshot")
		}
		return s
	}
	c := connect()
	defer c.Close()
	s := read(c)
	request := func(q Request, want string) Snapshot {
		t.Helper()
		if err := c.WriteJSON(q); err != nil {
			t.Fatal(err)
		}
		var a map[string]string
		if err := c.ReadJSON(&a); err != nil || len(a) != 2 || a["Error"] != want || a["RequestID"] != q.RequestID {
			t.Fatal(a, err)
		}
		return read(c)
	}
	for i, v := range s.Game.Cells {
		if v.Kind == nil && !v.Frontier {
			q := Request{RequestID: "blocked", ExpectedVersion: s.Version, Action: game.Action{Type: "MINE", Row: i / s.Game.Width, Col: i % s.Game.Width}}
			if got := request(q, "blocked"); got.Version != s.Version || got.Game.AP != 4 {
				t.Fatal("changed rejected state")
			}
			break
		}
	}
	q := Request{RequestID: "turn", ExpectedVersion: s.Version, Action: game.Action{Type: "END_TURN"}}
	if got := request(q, ""); got.Game.Round != 2 || got.Version != s.Version+1 {
		t.Fatal("version")
	}
	request(q, "duplicate")
	q.RequestID = "old"
	request(q, "stale")
	resume := connect()
	defer resume.Close()
	if got := read(resume); got.Game.Round != 2 || got.You != s.You {
		t.Fatal("resume")
	}
	var revoked map[string]string
	if err := c.ReadJSON(&revoked); err != nil || revoked["Error"] != "session" {
		t.Fatal(revoked, err)
	}
}
