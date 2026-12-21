package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card upfloor: the caster max-life floor of the underground_passage road is dropped (SoloLeveling has no life floor on roads);
// level and kit floors stay and the melee floor (180) stays. Two casters (Sorceress, Necromancer) pass at max life 50, a Paladin
// at max life 100 is still refused, an unknown class is an error naming it (d2.TraitsOf).
func TestUndergroundPassageCasterLifeFloorDropped(t *testing.T) {
	const pit = 10
	for _, tc := range []struct {
		class d2.Class
		maxL  int
		want  string
	}{
		{d2.Sorceress, 50, ""},
		{d2.Necromancer, 50, ""},
		{d2.Paladin, 100, "life 180 needed for the underground_passage road"},
	} {
		g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
		g.w.set(func(w *world) { w.class, w.level, w.area, w.maxL, w.life = tc.class, 12, 1, tc.maxL, tc.maxL })
		g.r.poll()
		got := g.r.earlyRouteWhy(g.r.latest(), pit)
		if tc.want == "" && got != "" || tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("%v max life %d: %q, want %q", tc.class, tc.maxL, got, tc.want)
		}
	}
	if _, err := d2.TraitsOf(d2.Class(99)); err == nil || !strings.Contains(err.Error(), "99") {
		t.Errorf("unknown class: %v, want an error naming it", err)
	}
}
