package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// sellCountTown counts the town's sell judgements (the expensive part of a guard look).
type sellCountTown struct {
	Townsman
	n     int
	calls *int
}

func (c sellCountTown) SellableCount(*d2.Snapshot) int { *c.calls++; return c.n }

// sellonce: choresDue judged the pack up to four times per look (poverty, low gold, makeRoomDue). Same plan as before, at most one
// judgement per snapshot. Two classes, the poverty branch and the low-gold branch.
func TestChoresDueJudgesSellsOncePerSnapshot(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, poor := range []bool{true, false} {
			g := newRig(t)
			calls := 0
			g.r.d.Town = sellCountTown{g.r.d.Town, 7, &calls}
			g.w.set(func(w *world) { w.class, w.level, w.area, w.gold0 = class, 13, 3, 19 })
			g.w.belt()
			g.r.poll()
			g.r.ob.poor = poor
			g.r.setSellLeft(0)
			s := g.r.latest()
			calls = 0
			plan, _, ok := g.r.choresDue(s)
			if calls > 1 {
				t.Errorf("%v poor=%v: %d sell judgements in one look, want at most 1", class, poor, calls)
			}
			if !ok || !plan.Sell {
				t.Errorf("%v poor=%v: sell not planned (%+v)", class, poor, plan)
			}
			before := calls
			g.r.choresDue(s)
			if calls != before {
				t.Errorf("%v poor=%v: a second look at the same snapshot judged again (%d -> %d)", class, poor, before, calls)
			}
		}
	}
}
