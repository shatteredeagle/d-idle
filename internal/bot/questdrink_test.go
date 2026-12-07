package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// The earned Paladin, seed 2603, 2026-12-07 (job 76af5b): the Tools of the Trade step failed at once every board tick in
// Catacombs Level 3 with 7 hostiles near. No action ran long enough for the guard to look, and the failure spend slept
// blind for 5 s each tick: life 43 % under a 50 % drink line, 5 healing potions in the belt, none drunk for 70 s. The
// failure spend is now a watched pause: it drinks and still spends its full game time (the failure gap must elapse).
func TestBoardFailSpendInFieldDrinks(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := fieldPauseRig(t, class, 36, 43, true, 1)
			t0 := g.clock.Now()
			g.r.boardFailSpend(context.Background(), true, false)
			if n := g.w.count("act drink-life"); n < 1 {
				t.Fatalf("no healing potion drunk while a failed quest step spent its time in the field: %s", g.w.log())
			}
			if spent := g.clock.Now().Sub(t0); spent != failSpend(true, false) {
				t.Fatalf("failure spend took %v, want %v (the failure gap must still elapse)", spent, failSpend(true, false))
			}
		})
	}
}

// A step that did not fail spends nothing and reads nothing; a town spend stays a plain sleep.
func TestBoardFailSpendNoFailOrTown(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := fieldPauseRig(t, class, 36, 43, true, 1)
			t0 := g.clock.Now()
			g.r.boardFailSpend(context.Background(), false, false)
			g.r.boardFailSpend(context.Background(), true, true)
			if g.clock.Now() != t0 || g.w.count("act ") != 0 {
				t.Fatalf("no failure: nothing spent, nothing done: %v %s", g.clock.Now().Sub(t0), g.w.log())
			}
			g = fieldPauseRig(t, class, 1, 43, false, 1)
			g.r.boardFailSpend(context.Background(), true, false)
			if n := g.w.count("act "); n != 0 {
				t.Fatalf("a town failure spend acted: %s", g.w.log())
			}
		})
	}
}

// The low-life wait (no potion, the way home failed) runs in the field too: the chicken line must still apply in it.
func TestLowLifeWaitInFieldChickens(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g := fieldPauseRig(t, class, 36, 20, true, 1)
			g.fight.safety = func(s *d2.Snapshot) SafetyAction {
				if s.Player.InTown() || s.Player.Life*100 >= 25*s.Player.MaxLife {
					return SafetyNone
				}
				return SafetyChicken
			}
			g.r.lowLifeWait("no potion, the way to town failed")
			if n := g.w.count("act chicken"); n < 1 {
				t.Fatalf("the low-life wait at 20%% life with a hostile near did not chicken: %s", g.w.log())
			}
		})
	}
}
