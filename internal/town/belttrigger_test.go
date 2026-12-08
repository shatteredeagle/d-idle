package town_test

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// Treatment town.beltTrigger: the empty-belt trip needs clvl 3, gold above 500 and a tome; the count trips are off.
func TestBeltTriggerTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			name       string
			gold, clvl int
			tome       bool
			want       bool
		}{
			{"all three", 600, 4, true, true},
			{"gold 500 is not above", 500, 4, true, false},
			{"clvl 2", 600, 2, true, false},
			{"no tome", 600, 4, false, false},
		} {
			r, _ := healBeltRig(t, class, c.gold)
			r.W.Player.Level = c.clvl
			r.Env.Tune.Town.TripMinHPPotions = 0
			r.Env.Tune.Town.BeltTrigger = 1
			if c.tome {
				r.W.Add("tbk", d2.ContInventory, 8, 3)
			}
			s, _ := r.W.Snapshot()
			got, why := r.T.NeedsTrip(s)
			if got2 := got && strings.Contains(why, "no healing potion"); got2 != c.want {
				t.Errorf("%v %s: trip %v %q, want %v", class, c.name, got, why, c.want)
			}
		}
	}
}

// The count trip (fewer than TripMinHPPotions) is silent under the treatment and unchanged without it.
func TestBeltTriggerDropsTheCountTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, on := range []int{0, 1} {
			r, _ := healBeltRig(t, class, 900)
			r.W.Add("hp1", d2.ContBelt, 4, 0) // one healing potion: not empty
			r.Env.Tune.Town.TripMinHPPotions = 4
			r.Env.Tune.Town.BeltTrigger = on
			r.W.Add("tbk", d2.ContInventory, 8, 3)
			s, _ := r.W.Snapshot()
			_, why := r.T.NeedsTrip(s)
			if got := strings.Contains(why, "low on healing potions"); got != (on == 0) {
				t.Errorf("%v beltTrigger %d: %q", class, on, why)
			}
		}
	}
}
