package town_test

import (
	"context"
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// fakeReviver is the merc wiring's revive hook: due while dead, the revive itself only counted.
type fakeReviver struct {
	dead bool
	runs int
}

func (f *fakeReviver) ReviveDue(*d2.Snapshot) bool { return f.dead }
func (f *fakeReviver) ReviveNow(context.Context) string {
	f.runs++
	f.dead = false
	return "merc revived"
}

// Card mercchores: the second merc revive of a visit runs right after the repair and before the shop, at the fixed list and
// at the routed one (town.plan 5), for a caster and a melee hero; a living merc skips it, and a plan without the hook has
// no such step.
func TestMercReviveRunsRightAfterRepair(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, stage := range []int{0, 5} {
			for _, dead := range []bool{true, false} {
				r := newRig(t)
				r.Env.Tune.Town.Plan = stage
				w := r.W
				w.Player.Class = cls
				dressed(w)
				w.Player.Level = 10
				rv := &fakeReviver{dead: dead}
				plan := town.FullPlan()
				plan.Revive = rv
				rep, err := r.T.Chores(context.Background(), plan)
				if err != nil {
					t.Fatalf("%v stage %d: %v", cls, stage, err)
				}
				names := make([]string, 0, len(rep.Steps))
				for _, s := range rep.Steps {
					names = append(names, s.Name)
				}
				ri, mi, si := slices.Index(names, "repair"), slices.Index(names, "mercrevive"), slices.Index(names, "shop")
				if ri < 0 || mi != ri+1 || si >= 0 && si < mi {
					t.Fatalf("%v stage %d: order %v", cls, stage, names)
				}
				want := 0
				if dead {
					want = 1
				}
				if rv.runs != want || rep.Steps[mi].Ran != dead {
					t.Fatalf("%v stage %d dead %v: runs %d step %+v", cls, stage, dead, rv.runs, rep.Steps[mi])
				}
			}
		}
		r := newRig(t)
		dressed(r.W)
		rep, _ := r.T.Chores(context.Background(), town.FullPlan())
		for _, s := range rep.Steps {
			if s.Name == "mercrevive" {
				t.Fatalf("%v: a plan without the hook ran %+v", cls, s)
			}
		}
	}
}
