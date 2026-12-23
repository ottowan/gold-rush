package bot

import "frontier/internal/game"

// Choose receives exactly the same view as a human seat.
func Choose(v game.View) game.Action {
	p := v.Me
	cart := p.Cart.Units()
	if cart == game.Capacity || cart > 0 && (p.Cart.Value() >= v.AP*6 || v.Round == game.Rounds && v.AP <= 2) {
		return game.Action{Type: "EXTRACT"}
	}
	if p.Stock.Units() > 0 {
		return game.Action{Type: "SELL", Amounts: p.Stock[:]}
	}
	if p.Tool < 2 && p.Cash >= v.Costs[p.Tool+1] && v.Round <= 6 {
		return game.Action{Type: "UPGRADE_PICKAXE"}
	}
	best := -1000.
	choice := -1
	survey := -1
	for i, c := range v.Cells {
		cost := v.Mining[p.Tool][i/v.Width/3]
		if !c.Frontier || cost == 0 || cost > v.AP {
			continue
		}
		score := float64(i/v.Width) * 0.6
		for _, j := range game.Neighbors(i, v.Width, true) {
			clue := v.Cells[j]
			if clue.Danger == nil {
				continue
			}
			unknown, h, o := 0, 0, 0
			for _, k := range game.Neighbors(j, v.Width, true) {
				kind := v.Cells[k].Kind
				if kind == nil {
					unknown++
				} else if *kind < 0 {
					h++
				} else if *kind > 0 {
					o++
				}
			}
			risk := float64(*clue.Danger-h) / float64(unknown)
			score -= risk * float64(6+cart*2)
			if clue.Rich != nil {
				score += 4 * float64(*clue.Rich-o) / float64(unknown)
			} else if unknown >= 4 {
				survey = j
			}
		}
		if score > best {
			best = score
			choice = i
		}
	}
	if survey >= 0 && v.AP == 4 && v.Round < 8 {
		return game.Action{Type: "SURVEY", Row: survey / v.Width, Col: survey % v.Width}
	}
	if choice >= 0 {
		return game.Action{Type: "MINE", Row: choice / v.Width, Col: choice % v.Width}
	}
	if cart > 0 {
		return game.Action{Type: "EXTRACT"}
	}
	return game.Action{Type: "END_TURN"}
}
