package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// The gold floor of P2 needs no new knob: the resource policy already marks a potion trip futile under resource.tripMinGold, the
// healing-floor trigger wants resource.kitPotionGold and the kit trip wants the price (V code, goal.go choresDue, kitgate.go).
// This pins the first: an empty purse with a potion in hand raises no resource trip, for two builds.
func TestEmptyPurseRaisesNoResourceTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, gold := range []int{5, 500} {
			g := admitRig(t, class, 12, 3, 176, 1, true)
			g.w.set(func(w *world) { w.gold0 = gold })
			g.r.poll()
			plan, _, ok := g.r.choresDue(g.r.latest())
			if got := ok && strings.Contains(plan.Reason, "resource:"); got != (gold == 500) {
				t.Errorf("%v gold %d: due %v (%q)", class, gold, ok, plan.Reason)
			}
		}
	}
}
