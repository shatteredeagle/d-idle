package bot

import (
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
)

// Lane-lab rerun 2026-12-31 (Sorceress 12): the destitute gear gate refused Cold Plains on the way to the body in Stony
// Field, all corpse tries failed in 1 ms. While the corpse run walks the gate is waived; bans still apply. Two classes.
func TestCorpseWalkWaivesTheDestituteGate(t *testing.T) {
	for _, class := range []d2.Class{0, d2.Class(3)} {
		g, s := gearRig(t, true, 0)
		g.r.e.Tune.Resource.GearGateMode = 0
		g.w.set(func(w *world) { w.class = class })
		g.w.belt() // no potions, no gold
		s, _ = g.w.snapshot()
		route := []int{3, 4}
		if err := g.r.routeAllowed(s, 2, 4, route); !errors.Is(err, errAreaGated) {
			t.Fatalf("class %d: destitute hero not refused outside a corpse run: %v", class, err)
		}
		g.r.corpseWalk.Store(true)
		if err := g.r.routeAllowed(s, 2, 4, route); err != nil {
			t.Fatalf("class %d: refused during the corpse walk: %v", class, err)
		}
		g.r.avoid[3] = g.clock.Now().Add(1e12)
		if err := g.r.routeAllowed(s, 2, 4, route); !errors.Is(err, errAreaGated) {
			t.Fatalf("class %d: a banned hop must still refuse: %v", class, err)
		}
	}
}
