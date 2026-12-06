package task_test

import (
	"testing"

	"d2lod-bot/internal/task"
)

// V lab 2026-12-06 (fresh Paladin, clvl 19 to 20): the plan's healing floor was clamped to what the hero carries (belt
// plus pack), the shop bought exactly that, the first fight drank one and the road guard closed again: a restock loop with
// gold in the pack. A clamped floor forgives one potion on the road guards; an unclamped floor does not.
func TestKitHealingSlackOnClampedFloor(t *testing.T) {
	for name, caster := range map[string]bool{"paladin": false, "sorceress": true} {
		w := routeWorld(19, func(w *task.World) { w.Caster = caster; w.ManaPotions = 9 })
		w.KitPlan = &task.KitPlan{Healing: 6, Portals: 1, HealingSlack: 1}
		w.Potions = 5
		if why := task.RouteKitWhy(w); why != "" {
			t.Errorf("%s: 5 potions under a clamped floor of 6: blocked (%s)", name, why)
		}
		w.Potions = 4
		if why := task.RouteKitWhy(w); why == "" {
			t.Errorf("%s: 4 potions under a clamped floor of 6 must still block", name)
		}
		w.KitPlan.HealingSlack = 0
		w.Potions = 5
		if why := task.RouteKitWhy(w); why == "" {
			t.Errorf("%s: an unclamped floor of 6 must block 5 potions", name)
		}
	}
}
