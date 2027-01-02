package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// quietLadder leaves only the chicken line of the ladder: no scroll, no potions, no crowd or early-portal rule, a hostile at range.
func quietLadder(t *testing.T, class d2.Class, life int) (*harness, *d2.Snapshot) {
	h := newHarness(t)
	h.s.class = class
	h.s.noTP = true
	h.s.life = float64(life)
	h.f.e.Tune.Boss.Behaviour = 1
	c := &h.f.e.Tune.Combat
	c.CrowdN, c.CrowdFarN, c.PortalEarlyPct, c.DrinkLifePct, c.LeaveTime, c.ArrivalRowOff = 0, 0, 0, 0, 0, 1
	h.s.addMon(10, clsFallen, 108, 100, 300, 0, 0)
	snap, _ := h.s.snapshot()
	return h, snap
}

// The row line, not the field line, decides in a staged run: row 20 vs field 10, and the reverse. Two builds, and Hell (the row
// replaces ChickenHellPct too, owner intent; docs/boss-staging.md).
func TestStagedRowLineDecidesNotTheFieldLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		for _, hell := range []bool{false, true} {
			for _, c := range []struct {
				row, field int
				want       SafetyAction
			}{{20, 10, Chicken}, {10, 20, SafetyNone}} {
				h, snap := quietLadder(t, class, 15)
				if hell {
					snap.Player.Difficulty = d2.Hell
					h.f.e.Tune.Combat.ChickenHellPct = c.field
				}
				h.f.e.Tune.Combat.ChickenPct = c.field
				plain := h.f.Safety(snap)
				wantPlain := SafetyNone
				if c.field >= 15 {
					wantPlain = Chicken
				}
				if plain != wantPlain {
					t.Fatalf("%v hell %v field %d unstaged: %v, want %v", class, hell, c.field, plain, wantPlain)
				}
				h.f.SetStaged(c.row)
				if got := h.f.Safety(snap); got != c.want {
					t.Errorf("%v hell %v row %d field %d at 15 percent: %v, want %v", class, hell, c.row, c.field, got, c.want)
				}
			}
		}
	}
}

// Hardcore keeps the higher of the row line and its mode line in a staged run (card stagedfix, review D5-2): at 20 percent a hardcore
// hero with the mode line 45 leaves, a softcore hero with the row line 10 does not.
func TestStagedHardcoreKeepsItsModeLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		for _, hard := range []bool{true, false} {
			h, snap := quietLadder(t, class, 20)
			h.f.SetHardcore(hard)
			h.f.e.Tune.Combat.ChickenPct, h.f.e.Tune.Combat.ChickenHellPct = 45, 50
			h.f.SetStaged(10)
			want := SafetyNone
			if hard {
				want = Chicken
			}
			if got := h.f.Safety(snap); got != want {
				t.Errorf("%v hardcore %v at 20 percent: %v, want %v", class, hard, got, want)
			}
		}
	}
}

// Portal-early is skipped when the boss is under the row's noRetreatBossPct and the hero is above the row line (review D1-1): the
// hero drinks and the boss dies instead of regenerating while the hero is in town. Without the row value the portal still opens.
func TestStagedPortalEarlySkippedForANearlyDeadBoss(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		for _, bossPct := range []float64{5, 60} {
			h := newHarness(t)
			h.s.class = class
			h.s.life = 35
			h.f.e.Tune.Boss.Behaviour = 1
			h.f.e.Tune.Combat.CrowdN, h.f.e.Tune.Combat.CrowdFarN, h.f.e.Tune.Combat.ArrivalRowOff = 0, 0, 1
			h.s.stock(itHP1, 0, 3)
			m := h.s.addMon(10, clsBoss, 108, 100, 3000, 0, 0)
			m.hp = m.maxH * bossPct / 100
			snap, _ := h.s.snapshot()
			h.f.SetStaged(10)
			h.f.SetStagedFinish(15)
			want := TownPortal
			if bossPct < 15 {
				want = DrinkLife
			}
			if got := h.f.Safety(snap); got != want {
				t.Errorf("%v boss at %v percent, hero 35: %v, want %v", class, bossPct, got, want)
			}
			h.f.SetStagedFinish(0)
			if got := h.f.Safety(snap); got != TownPortal {
				t.Errorf("%v boss at %v percent, no row value: %v, want the portal", class, bossPct, got)
			}
		}
	}
}
