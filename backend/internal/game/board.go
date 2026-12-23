package game

import (
	"math/rand/v2"
	"slices"
)

const (
	Rounds       = 8
	Capacity     = 4
	BaseAP       = 4
	StartingGold = 15
	retries      = 48
)

var Prices = Bag{3, 5, 8, 12, 20, 30}
var Costs = [3]int{0, 18, 35}
var Widths = [6]int{0, 8, 8, 10, 12, 14}
var Mining = [3][3]int{{1, 0, 0}, {1, 2, 0}, {1, 1, 2}}
var layers = []struct {
	ore, hazard int
	weights     Bag
}{
	{50, 10, Bag{55, 40, 5}},
	{50, 20, Bag{15, 25, 30, 25, 5}},
	{45, 30, Bag{0, 5, 15, 35, 30, 15}},
}

type tile struct {
	kind int
	open bool
} // -1 collapse, 0 rock, 1..6 ore
type board struct {
	w     int
	cells []tile
}

func Neighbors(i, w int, diagonal bool) []int {
	var out []int
	for r := i/w - 1; r <= i/w+1; r++ {
		for c := i%w - 1; c <= i%w+1; c++ {
			if r >= 0 && r < 9 && c >= 0 && c < w && r*w+c != i && (diagonal || r == i/w || c == i%w) {
				out = append(out, r*w+c)
			}
		}
	}
	return out
}
func (b board) valid() bool {
	seen := map[int]bool{}
	var q []int
	safe := 0
	var core [7]bool
	for i, t := range b.cells {
		if t.kind >= 0 {
			safe++
			core[t.kind] = true
		}
		if t.open {
			q = append(q, i)
			seen[i] = true
		}
	}
	bottom := false
	for len(q) > 0 {
		i := q[0]
		q = q[1:]
		if i >= 6*b.w {
			bottom = true
		}
		for _, j := range Neighbors(i, b.w, false) {
			if !seen[j] && b.cells[j].kind >= 0 {
				seen[j] = true
				q = append(q, j)
			}
		}
	}
	return bottom && len(seen)*100 >= 85*safe && core[1] && core[2] && core[4] && core[5] && core[6]
}
func generate(w int, r *rand.Rand, limit int) board {
retry:
	for attempt := 0; attempt <= limit; attempt++ {
		fallback := attempt == limit
		b := board{w, make([]tile, 9*w)}
		gates := (w + 2) / 4
		for k := 0; k < gates; k++ {
			b.cells[(2*k+1)*w/(2*gates)].open = true
		}
		size := 3 * w
		for d, l := range layers {
			start := d * size
			free := func(i int) bool { return i >= start && i < start+size && !b.cells[i].open && b.cells[i].kind == 0 }
			order := r.Perm(size)
			if fallback { // serpentine veins, cave-ins along right edge
				for k := range order {
					row := k / w
					c := k % w
					if row%2 == 1 {
						c = w - 1 - c
					}
					order[k] = row*w + c
				}
				left := (size*l.hazard + 50) / 100
				for c := w - 1; c >= 0 && left > 0; c-- {
					for row := 2; row >= 0 && left > 0; row-- {
						i := start + row*w + c
						if free(i) {
							b.cells[i].kind = -1
							left--
						}
					}
				}
			}
			next := func() int {
				for _, k := range order {
					if free(start + k) {
						return start + k
					}
				}
				panic("invalid layer balance")
			}
			required := [][]int{{1, 2}, {4}, {5, 6}}[d]
			for left := (size*l.ore + 50) / 100; left > 0; {
				n := min(left, 2+r.IntN(3))
				if fallback {
					n = min(2, left)
				}
				if left == 3 {
					n = 3
				} else if left-n == 1 {
					n--
				}
				pick := r.IntN(100)
				ore := 1
				for pick >= l.weights[ore-1] {
					pick -= l.weights[ore-1]
					ore++
				}
				if fallback && len(required) > 0 {
					ore = required[0]
					required = required[1:]
				}
				// Grow a connected vein before committing it. Skip trapped starts.
				vein := make([]int, 0, n)
				for _, k := range order {
					if !free(start + k) {
						continue
					}
					vein = append(vein[:0], start+k)
					for j := 0; j < len(vein) && len(vein) < n; j++ {
						adj := Neighbors(vein[j], w, false)
						if !fallback {
							r.Shuffle(len(adj), func(a, b int) { adj[a], adj[b] = adj[b], adj[a] })
						}
						for _, v := range adj {
							if free(v) && !slices.Contains(vein, v) {
								vein = append(vein, v)
								if len(vein) == n {
									break
								}
							}
						}
					}
					if len(vein) == n {
						break
					}
				}
				if len(vein) != n {
					continue retry
				}
				for _, v := range vein {
					b.cells[v].kind = ore
				}
				left -= n
			}
			if !fallback {
				for k := 0; k < (size*l.hazard+50)/100; k++ {
					b.cells[next()].kind = -1
				}
			}

		}
		if b.valid() {
			return b
		}
	}
	panic("invalid fallback balance")
}
