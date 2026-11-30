package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// A crowd-abandon ban (reason route) on a hop that the waypoint trip jumps over must not hide the target: the static
// door graph ignores waypoints (LIVE sorcplateau: 43 false "route crosses a banned area" skips). A walk that really
// crosses the banned area (no active waypoint past it, or the ban after the jump) stays refused. Two classes.
func TestRouteBanFollowsTheWaypointHop(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		q := &fakeQuests{}
		g := campaignRig(t, q, 12)
		g.w.set(func(w *world) { w.class, w.area = class, 1 })
		g.r.poll()
		s := g.r.latest()
		g.mover.routeFn = func(from, to int) ([]int, error) { return []int{2, 3, 4, 5, 6, 7}, nil }
		g.r.avoid[3], g.r.avoidWhy[3] = g.clock.Now().Add(10*time.Minute), whyRoute

		q.v.WPs = map[int]bool{1: true, 6: true}
		if h, _ := g.r.routeBan(s, 7); h != 0 {
			t.Fatalf("class %v: waypoint 6 is active, the walk skips area 3, got ban %d", class, h)
		}
		q.v.WPs = map[int]bool{1: true} // waypoint 6 known inactive: the walk goes exit by exit through 3
		if h, _ := g.r.routeBan(s, 7); h != 3 {
			t.Fatalf("class %v: no active waypoint, the walk crosses area 3, got %d", class, h)
		}
		q.v.WPs = map[int]bool{1: true, 6: true}
		g.r.avoid[7], g.r.avoidWhy[7] = g.clock.Now().Add(10*time.Minute), whyRoute
		if h, _ := g.r.routeBan(s, 7); h != 7 {
			t.Fatalf("class %v: a banned area after the jump still blocks, got %d", class, h)
		}
		delete(g.r.avoid, 7)
		g.r.avoidWhy[3] = whyDeath
		if h, _ := g.r.routeBan(s, 7); h != 3 {
			t.Fatalf("class %v: a death ban on a jumped hop is a danger and blocks, got %d", class, h)
		}
	}
}
