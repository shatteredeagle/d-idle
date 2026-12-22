package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card stallroot3 (SXQD6110, SXQN6110, SXO6110: clvl 20, 32 to 44 gold, no scroll, 3169 s in town). The poverty farm of a hero
// with no town portal took Pit Level 2, a hero-gated farm-band row (plan.Gated) that allPlanSteps did not list: the
// home-reach and closed-road exclusions never saw it, so Plan.Pick offered it, its walk crosses the closed Underground
// Passage, and the walk was refused every time. A broke hero must be offered only areas its walk may take.
func TestBrokeHeroIsNotOfferedGatedFarmRowsBehindTheClosedRoad(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
		if err := g.r.d.Plan.ApplyFarmBand(); err != nil {
			t.Fatal(err)
		}
		g.mover.routeFn = func(from, to int) ([]int, error) {
			chain := []int{2, 3, 4, 10, 5, 6, 7, 12, 16}
			var path []int
			for _, a := range chain {
				path = append(path, a)
				if a == to {
					return path, nil
				}
			}
			return []int{2, to}, nil
		}
		g.w.set(func(w *world) {
			w.class, w.level, w.area, w.maxL, w.life, w.gold0 = class, 20, 4, 900, 900, 32
			var keep []d2.Unit
			for _, u := range w.items {
				if u.Class != 5 { // no portal scroll
					keep = append(keep, u)
				}
			}
			w.items = keep
		})
		g.r.Start(reach(30))
		s := g.r.poll()
		g.r.loop.wp.init()
		for _, a := range []int{3, 4, 5, 6, 27, 35} {
			g.r.loop.wp.touched[wpKey{0, a}] = true
		}
		if why := g.r.earlyRouteWhy(s, 10); why == "" {
			t.Fatalf("%v: the road is open: the rig does not reproduce the stall", class)
		}
		g.r.updateStarvation(s)
		a, ok := g.r.starveArea(s)
		if !ok {
			continue // nothing offered: the normal picker then runs with its own exclusions
		}
		hops, _ := g.mover.Route(4, a)
		for _, h := range hops {
			if h == 10 || h == 5 {
				t.Errorf("%v: poverty farm %d: its walk %v crosses the closed road", class, a, hops)
			}
		}
	}
}
