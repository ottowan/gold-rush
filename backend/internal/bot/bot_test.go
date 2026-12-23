package bot

import (
	"frontier/internal/game"
	"testing"
)

func TestFinish(t *testing.T) {
	for n := 2; n <= 5; n++ {
		for i := 0; i < 20; i++ {
			g := game.New(n, [32]byte{byte(i)})
			for steps := 0; !g.Over; steps++ {
				v := g.View(g.Active)
				a := Choose(v)
				if err := g.Apply(g.Active, a); err != "" || steps >= n*32 {
					t.Fatal(a, err)
				}
			}
		}
	}
}
