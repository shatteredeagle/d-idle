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
		low := routeWorld(5, func(w *task.World) { w.Caster = caster; w.ManaPotions = 9; w.TowerMinLevel = 15 })
		if task.TowerLeaveWhy(low) == "" {
			t.Errorf("%s: the level grounds of the tower leave verdict must stay", name)
		}
	}
}

// A hero already in the Forgotten Tower with a thinned mana kit (the guard's 3 potions halved to 1) is not closed out;
// entering is still blocked and an empty belt turns round. The mana floor is asked only of a caster (World.Caster is
// filled from the class table), so the Paladin never sees it.
func TestTowerLeaveHalvesTheManaKit(t *testing.T) {
	for name, caster := range map[string]bool{"paladin": false, "sorceress": true} {
		w := routeWorld(19, func(w *task.World) {
			w.Caster = caster
			if caster { // fillTower sets the floor only for a mana class
				w.TowerKitMana = 3
			}
			w.HasMerc = true
			w.MaxLife = 300
			w.TowerMinLevel = 15
			w.Potions = 9
		})
		w.ManaPotions = 1
		enter, leave := task.TowerWhy(w), task.TowerLeaveWhy(w)
		if caster && (enter == "" || leave != "") {
			t.Errorf("%s: 1 of 3 mana potions: enter %q (want blocked), leave %q (want open)", name, enter, leave)
		}
		w.ManaPotions = 0
		if caster && task.TowerLeaveWhy(w) == "" {
			t.Errorf("%s: no mana potion left must turn round", name)
		}
		if !caster && (task.TowerWhy(w) != "" || task.TowerLeaveWhy(w) != "") {
			t.Errorf("%s: a non-caster is never asked for mana potions: %q", name, task.TowerWhy(w))
		}
	}
}
