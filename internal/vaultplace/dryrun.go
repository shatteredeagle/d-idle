package vaultplace

import "fmt"

// Drop is one input of a dry run. Player selects the player chain (never filtered, never lost).
type Drop struct {
	Item      Item
	Footprint Footprint
	Player    bool
}

// Stats counts a dry run's outcomes and the cells it filled.
type Stats struct {
	Placed, Ignored, Nowhere, Shelf int
	Cells                           int // grid cells newly covered (a joined stack adds none)
}

// DryRun places drops one after another on a copy of the occupancy, as the recorder would, and returns each
// decision and the totals. Nothing outside is changed. It is the replay the pacing review uses (design 11, 13).
func (p *Placer) DryRun(drops []Drop, tabs []Tab, occ Occupancy, door Door) ([]Decision, Stats) {
	lay := Layout{}
	for _, t := range tabs {
		lay[t.ID] = append([]Unit(nil), occ.Units(t.ID)...)
	}
	out := make([]Decision, len(drops))
	var st Stats
	for i, d := range drops {
		var dec Decision
		if d.Player {
			dec = p.PlanPlayer(d.Item, d.Footprint, tabs, lay)
		} else {
			dec = p.Plan(d.Item, d.Footprint, tabs, lay, door)
		}
		out[i] = dec
		switch dec.Outcome {
		case Place:
			st.Placed++
			if dec.At.Slot == "" && !dec.Stack {
				st.Cells += dec.At.W * dec.At.H
			}
			lay[dec.At.Tab] = append(lay[dec.At.Tab], Unit{ID: fmt.Sprintf("dry-%d", i), At: dec.At,
				Hash: d.Item.Hash, Code: d.Item.Code, Types: d.Item.Types})
		case Ignore:
			st.Ignored++
		case Nowhere:
			st.Nowhere++
		case Shelf:
			st.Shelf++
		}
	}
	return out, st
}
