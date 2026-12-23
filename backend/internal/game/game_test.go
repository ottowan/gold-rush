package game

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

func TestGeneration(t *testing.T) {
	for n := 1; n <= 5; n++ {
		for i := 0; i < 200; i++ {
			seed := [32]byte{byte(i)}
			b := New(n, seed).board
			if !b.valid() || !reflect.DeepEqual(b, New(n, seed).board) || reflect.DeepEqual(b, New(n, [32]byte{byte(i + 1)}).board) {
				t.Fatal(n, i)
			}
			for _, x := range []board{b, generate(b.w, rand.New(rand.NewChaCha8(seed)), 0)} {
				gates := 0
				for d, l := range layers {
					ore, h := 0, 0
					for j, c := range x.cells[d*3*b.w : (d+1)*3*b.w] {
						if c.open {
							gates++
							if d != 0 || j >= b.w || c.kind != 0 {
								t.Fatal(c)
							}
						}
						if c.kind < 0 {
							h++
						} else if c.kind > 0 {
							ore++
							adjacent := false
							for _, near := range Neighbors(d*3*b.w+j, b.w, false) {
								if x.cells[near].kind == c.kind {
									adjacent = true
								}
							}
							if !adjacent {
								t.Fatal("isolated ore")
							}
						}
					}
					if ore != (3*b.w*l.ore+50)/100 || h != (3*b.w*l.hazard+50)/100 {
						t.Fatal(d)
					}
				}
				if gates < 2 || gates > 4 || !x.valid() {
					t.Fatal(gates)
				}
			}
		}
	}
}
func fixture(n int) *Game {
	g := New(n, [32]byte{})
	g.Active = 0
	g.first = 0
	g.board = board{8, make([]tile, 72)}
	g.board.cells[0].open = true
	return g
}
func apply(t *testing.T, g *Game, a Action) {
	t.Helper()
	if err := g.Apply(g.Active, a); err != "" {
		t.Fatal(a, err)
	}
}
func reject(t *testing.T, g *Game, id int, a Action) {
	t.Helper()
	before := fmt.Sprintf("%#v", g)
	if g.Apply(id, a) == "" || before != fmt.Sprintf("%#v", g) {
		t.Fatal(a)
	}
}
func TestSolo(t *testing.T) {
	g := fixture(1)
	g.board.cells[1].kind = 1
	for _, a := range []Action{{Type: "MINE", Col: 1}, {Type: "SURVEY"}, {Type: "EXTRACT"}, {Type: "SELL", Amounts: []int{1, 0, 0, 0, 0, 0}}, {Type: "UPGRADE_PICKAXE"}} {
		apply(t, g, a)
	}
	if g.Round != 2 || g.AP != 3 || *g.View(0).Cells[0].Rich != 1 {
		t.Fatal()
	}
	for !g.Over {
		apply(t, g, Action{Type: "END_TURN"})
	}
	if r := g.View(0).Results[0]; r.Score != 9 || r.Used != 5 || r.Mined != 1 {
		t.Fatal(r)
	}
	reject(t, g, 0, Action{Type: "MINE", Row: 1})
}
func TestCluesPrivacy(t *testing.T) {
	g := fixture(2)
	b := g.board.cells
	b[1] = tile{-1, true}
	b[8].kind = 6
	b[9].kind = 2
	reject(t, g, 1, Action{Type: "END_TURN"})
	reject(t, g, 0, Action{Type: "MINE", Row: 1, Col: 1})
	reject(t, g, 0, Action{Type: "MINE"})
	apply(t, g, Action{Type: "SURVEY"})
	reject(t, g, 0, Action{Type: "SURVEY"})
	v := g.View(0).Cells[0]
	if *v.Rich != 2 || *v.Danger != 1 {
		t.Fatal(v)
	}
	g.players[0].Stock[5] = 42
	g.players[0].Cart[3] = 3
	other := g.View(1)
	data, _ := json.Marshal(other)
	for _, s := range []string{"Rich", "seed", "token", "42"} {
		if strings.Contains(string(data), s) {
			t.Fatal(s)
		}
	}
	if other.Me.Cart.Units() != 0 || other.Cells[8].Kind != nil {
		t.Fatal()
	}
	b[8].kind = 3
	if !reflect.DeepEqual(other, g.View(1)) {
		t.Fatal("hidden leak")
	}
}
func TestLimits(t *testing.T) {
	g := fixture(1)
	p := &g.players[0]
	reject(t, g, 0, Action{Type: "EXTRACT"})
	reject(t, g, 0, Action{Type: "UPGRADE_PICKAXE"})
	p.Stock = Bag{1, 1}
	for _, n := range []int{-1, 2, 0} {
		a := []int{1, n, 0, 0, 0, 0}
		if n == 0 {
			a[0] = 0
		}
		reject(t, g, 0, Action{Type: "SELL", Amounts: a})
	}
	p.Cart = Bag{1, 1, 1, 1}
	g.board.cells[1].kind = -1
	reject(t, g, 0, Action{Type: "MINE", Col: 1})
	p.Cart[2] = 0
	apply(t, g, Action{Type: "MINE", Col: 1})
	apply(t, g, Action{Type: "END_TURN"})
	if p.Cart != (Bag{1, 1}) || p.Stock != (Bag{1, 1}) || p.Hits != 1 {
		t.Fatal(p)
	}
	g.board.cells[16].open = true
	deep := Action{Type: "MINE", Row: 3}
	reject(t, g, 0, deep)
	p.Cash = 53
	up := Action{Type: "UPGRADE_PICKAXE"}
	apply(t, g, up)
	if p.Cash != 35 || p.Tool != 1 {
		t.Fatal()
	}
	g.AP = 1
	reject(t, g, 0, deep)
	apply(t, g, up)
	reject(t, g, 0, up)
	apply(t, g, deep)
	if g.AP != 3 || p.Cash != 0 {
		t.Fatal()
	}
}
func TestRotation(t *testing.T) {
	g := fixture(5)
	for r := 0; r < 8; r++ {
		for s := 0; s < 5; s++ {
			if g.Round != r+1 || g.Active != (r+s)%5 {
				t.Fatal()
			}
			g.Timeout()
		}
	}
	g.players[0].Cash = 14
	g.players[0].Stock[0] = 1
	g.players[2].Cart[5] = 4
	rs := g.View(0).Results
	if !g.Over || rs[3].Rank != 1 || rs[4].Rank != 5 || rs[0].Score != 15 {
		t.Fatal(rs)
	}
}
