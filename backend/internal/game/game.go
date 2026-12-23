package game

import (
	"math/rand/v2"
	"sort"
)

type Bag [6]int

func (b Bag) Units() int {
	n := 0
	for _, x := range b {
		n += x
	}
	return n
}
func (b Bag) Value() int {
	n := 0
	for i, x := range b {
		n += x * Prices[i]
	}
	return n
}

type Inventory struct {
	Cash, Tool, Spent, Mined, Hits, Used int
	Cart, Stock                          Bag
}
type player struct {
	Inventory
	surveyed map[int]bool
}
type Game struct {
	board             board
	players           []player
	first, step       int
	Round, Active, AP int
	Over              bool
	log               []Event
}
type Event struct {
	Seat                 int
	Type                 string
	Row, Col, Kind, Lost int
}
type Action struct {
	Type     string
	Row, Col int
	Amounts  []int
}
type Cell struct {
	Kind     *int `json:",omitempty"`
	Danger   *int `json:",omitempty"`
	Rich     *int `json:",omitempty"`
	Frontier bool
}
type Result struct{ Seat, Rank, Score, Cash, StockPoints, ToolPoints, Mined, Hits, Used int }
type View struct {
	Width, Round, Active, AP int
	Me                       Inventory
	Tools                    []int
	Cells                    []Cell
	Log                      []Event
	Results                  []Result
	Prices                   Bag
	Costs                    [3]int
	Mining                   [3][3]int
}

func New(n int, seed [32]byte) *Game {
	r := rand.New(rand.NewChaCha8(seed))
	first := r.IntN(n)
	g := &Game{board: generate(Widths[n], r, retries), Round: 1, Active: first, first: first, AP: BaseAP}
	for range n {
		g.players = append(g.players, player{Inventory: Inventory{Cash: StartingGold}, surveyed: map[int]bool{}})
	}
	return g
}
func (b board) frontier(i int) bool {
	if b.cells[i].open {
		return false
	}
	for _, j := range Neighbors(i, b.w, false) {
		t := b.cells[j]
		if t.open && t.kind >= 0 {
			return true
		}
	}
	return false
}
func (g *Game) View(id int) View {
	b := g.board
	p := g.players[id]
	v := View{Width: b.w, Round: g.Round, Active: g.Active, Me: p.Inventory, Prices: Prices, Costs: Costs, Mining: Mining, Log: append([]Event{}, g.log...)}
	if id == g.Active && !g.Over {
		v.AP = g.AP
	}
	for _, x := range g.players {
		v.Tools = append(v.Tools, x.Tool)
	}
	for i, t := range b.cells {
		c := Cell{Frontier: b.frontier(i)}
		if t.open {
			c.Kind = &t.kind
			if t.kind >= 0 {
				danger, rich := 0, 0
				for _, j := range Neighbors(i, b.w, true) {
					k := b.cells[j].kind
					if k < 0 {
						danger++
					} else if k > 0 {
						rich++
					}
				}
				c.Danger = &danger
				if p.surveyed[i] {
					c.Rich = &rich
				}
			}
		}
		v.Cells = append(v.Cells, c)
	}
	if g.Over {
		v.Results = g.results()
	}
	return v
}
func (g *Game) results() []Result {
	var out []Result
	for i, p := range g.players {
		s, u := p.Stock.Value()/2, p.Spent/2
		out = append(out, Result{i, 0, p.Cash + s + u, p.Cash, s, u, p.Mined, p.Hits, p.Used})
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		return a.Score > b.Score || a.Score == b.Score && a.Cash > b.Cash
	})
	for i, x := range out {
		out[i].Rank = i + 1
		if i > 0 && x.Score == out[i-1].Score && x.Cash == out[i-1].Cash {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out
}
func (g *Game) Apply(id int, a Action) string {
	if g.Over {
		return "over"
	}
	if id != g.Active {
		return "turn"
	}
	p := &g.players[id]
	b := g.board
	cost := 1
	e := Event{Seat: id, Type: a.Type}
	switch a.Type {
	case "MINE", "SURVEY":
		if a.Row < 0 || a.Row >= 9 || a.Col < 0 || a.Col >= b.w {
			return "invalid"
		}
		i := a.Row*b.w + a.Col
		t := &b.cells[i]
		e.Row = a.Row
		e.Col = a.Col
		if a.Type == "SURVEY" {
			if !t.open || t.kind < 0 || p.surveyed[i] {
				return "survey"
			}
			p.surveyed[i] = true
		} else {
			if p.Cart.Units() >= Capacity {
				return "fullCart"
			}
			if !b.frontier(i) {
				return "blocked"
			}
			cost = Mining[p.Tool][a.Row/3]
			if cost == 0 {
				return "depth"
			}
			if cost > g.AP {
				return "ap"
			}
			t.open = true
			e.Kind = t.kind
			if t.kind > 0 {
				p.Cart[t.kind-1]++
				p.Mined++
			}
			if t.kind < 0 {
				p.Hits++
				e.Lost = p.Cart.Units() / 2
				for range e.Lost {
					best := -1
					for j, n := range p.Cart {
						if n > 0 && (best < 0 || Prices[j] > Prices[best]) {
							best = j
						}
					}
					p.Cart[best]--
				}
			}
		}
	case "EXTRACT":
		if p.Cart.Units() == 0 {
			return "emptyCart"
		}
		for i, x := range p.Cart {
			p.Stock[i] += x
		}
		p.Cart = Bag{}
	case "SELL":
		if len(a.Amounts) != 6 {
			return "invalid"
		}
		var sale Bag
		for i, n := range a.Amounts {
			if n < 0 || n > p.Stock[i] {
				return "invalid"
			}
			sale[i] = n
		}
		if sale.Units() == 0 {
			return "invalid"
		}
		for i, n := range sale {
			p.Stock[i] -= n
		}
		p.Cash += sale.Value()
	case "UPGRADE_PICKAXE":
		if p.Tool >= 2 {
			return "max"
		}
		price := Costs[p.Tool+1]
		if p.Cash < price {
			return "funds"
		}
		p.Tool++
		p.Cash -= price
		p.Spent += price
	case "END_TURN":
		cost = 0
	default:
		return "invalid"
	}
	p.Used += cost
	g.AP -= cost
	g.log = append(g.log, e)
	if len(g.log) > 12 {
		g.log = g.log[1:]
	}
	if g.AP == 0 || cost == 0 {
		g.advance()
	}
	return ""
}
func (g *Game) Timeout() {
	if g.Apply(g.Active, Action{Type: "END_TURN"}) == "" {
		g.log[len(g.log)-1].Type = "timeout"
	}
}
func (g *Game) advance() {
	n := len(g.players)
	g.step++
	if g.step == n {
		if g.Round == Rounds {
			g.Over = true
			g.AP = 0
			return
		}
		g.Round++
		g.step = 0
		g.first = (g.first + 1) % n
	}
	g.Active = (g.first + g.step) % n
	g.AP = BaseAP
}
