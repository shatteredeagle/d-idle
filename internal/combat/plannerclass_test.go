package combat

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// card inputminion (criteria of input.planner: a skill-select drill on two classes, each select verified by reading the
// hand back): the Paladin aura Might (98, right hand) and the Sorceress Fire Bolt (36, left hand) both go out as the
// select verb with no popup click, and the hand read back is the skill asked for. Must fail if the planner skipped the
// verb, clicked, or did not verify.
func TestPlannerSelectsPerClass(t *testing.T) {
	for _, c := range []struct {
		class string
		id    int
		left  bool
	}{{"Paladin", 98, false}, {"Sorceress", 36, true}} {
		h, g := plannerHarness(t, true, input.CapSelect)
		g.effect = true
		h.f.snapFn = func() (*d2.Snapshot, error) { s, _ := g.snap(); s.Player.LeftSkill = g.left; return s, nil }
		var err error
		if c.left {
			err = h.f.SetLeft(context.Background(), c.id)
		} else {
			err = h.f.SetRight(context.Background(), c.id)
		}
		if err != nil {
			t.Fatalf("%s: %v", c.class, err)
		}
		got := g.right
		if c.left {
			got = g.left
		}
		if v, k, cl, _ := h.f.e.Planner.Counts(); got != c.id || g.clicks != 0 || v != 1 || k+cl != 0 {
			t.Fatalf("%s: hand %d clicks %d counts %d/%d/%d", c.class, got, g.clicks, v, k, cl)
		}
	}
}
