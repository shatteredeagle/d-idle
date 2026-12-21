package bot

import (
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card stallroot2 (SXL3009, 3475 s in town: clvl 20, 56 gold, no scroll, "no town portal for the underground_passage road").
// The picker offered areas whose walk crosses the Underground Passage; the walk was refused every time. A hero that cannot
// pay the scroll must be offered an area its walk may take, and a logged poverty farm line ends the loop.
func TestBrokeHeroIsNotOfferedAreasBehindTheClosedRoad(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name   string
			gold   int
			behind bool // areas past the Underground Passage are still offered
		}{
			{"broke", 56, false},
			{"can pay a scroll", 500, true},
		} {
			buf := &lockedBuf{}
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
			g.mover.routeFn = func(from, to int) ([]int, error) {
				chain := []int{2, 3, 4, 10, 5, 6, 7, 12, 16} // Stony Field, the passage, Dark Wood, ..., Pit 2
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
				w.class, w.level, w.area, w.maxL, w.life, w.gold0 = class, 20, 1, 900, 900, tc.gold
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 5 { // no portal scroll
						keep = append(keep, u)
					}
				}
				w.items = keep
			})
			g.r.Start(reach(30))
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			s := g.r.poll()
			g.r.loop.wp.init()
			for _, a := range []int{3, 4, 5, 6, 27, 35} { // the waypoints of a hero that has been through the Catacombs
				g.r.loop.wp.touched[wpKey{0, a}] = true
			}
			if why := g.r.earlyRouteWhy(s, 10); why == "" {
				t.Fatalf("%v %s: the road is open: the rig does not reproduce the stall", class, tc.name)
			}
			g.r.updateStarvation(s)
			a, ok := g.r.starveArea(s)
			if !ok {
				t.Fatalf("%v %s: no poverty farm area", class, tc.name)
			}
			hops, _ := g.mover.Route(1, a)
			crosses := false
			for _, h := range hops {
				crosses = crosses || h == 10 || h == 5
			}
			if !tc.behind && crosses {
				t.Errorf("%v %s: poverty farm %d: its walk %v crosses the closed road, the guard refuses it every time", class, tc.name, a, hops)
			}
			if err := g.r.routeAllowed(s, 1, a, hops); !tc.behind && err != nil {
				t.Errorf("%v %s: the picked area %d is refused on the walk: %v", class, tc.name, a, err)
			}
			// the goal loop's own pick, with its log line: no refused target, a logged poverty farm
			if tgt, ok := g.r.target0(s, g.r.control()); !tc.behind {
				th, _ := g.mover.Route(1, tgt)
				if !ok || g.r.routeAllowed(s, 1, tgt, th) != nil || !strings.Contains(buf.String(), "poverty mode: farming") {
					t.Errorf("%v %s: target0 %d %v, log %q", class, tc.name, tgt, ok, buf.String())
				}
			}
		}
	}
}
