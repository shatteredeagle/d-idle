package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/task"
)

// The road kit self-heal (route.kitRelaxMin, card potionloop2): a floor the hero cannot hold for the knob's game minutes
// forgives one more potion; a hero that holds the floor again restarts the clock; 0 turns it off. Melee and caster
// worlds: the rule reads only the healing count and the plan.
func TestRelaxKitForgivesOnePotionAfterTheKnobMinutes(t *testing.T) {
	for name, caster := range map[string]bool{"paladin": false, "sorceress": true} {
		g := newRig(t)
		g.r.e.Tune.Route.KitRelaxMin = 30
		world := func(potions int) task.World {
			return task.World{Caster: caster, Potions: potions, KitPlan: &task.KitPlan{Healing: 6, HealingSlack: 1, Portals: 1}}
		}
		w := world(4)
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 0 {
			t.Fatalf("%s: relaxed at the first short look", name)
		}
		g.clock.Sleep(29 * time.Minute)
		w = world(4)
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 0 {
			t.Fatalf("%s: relaxed before the knob's minutes", name)
		}
		g.clock.Sleep(time.Minute)
		w = world(3)
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 1 || task.KitHealingFloor(w) != 4 {
			t.Fatalf("%s: after 30 short minutes relax=%d floor=%d, want 1 and 4", name, w.KitPlan.Relax, task.KitHealingFloor(w))
		}
		w = world(5) // the shop reached the floor: the clock restarts
		g.r.relaxKit(&w, nil)
		g.clock.Sleep(31 * time.Minute)
		w = world(4)
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 0 {
			t.Fatalf("%s: the clock did not restart when the floor was held", name)
		}
		g.r.e.Tune.Route.KitRelaxMin = 0
		g.clock.Sleep(60 * time.Minute)
		w = world(4)
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 0 {
			t.Fatalf("%s: knob 0 must turn the self-heal off", name)
		}
	}
}

// town.beltTrigger on: the plan floor is not read, so the self-heal neither relaxes nor logs (card kitrelaxlog). Two builds.
func TestRelaxKitIsNoOpWithBeltTrigger(t *testing.T) {
	for name, caster := range map[string]bool{"paladin": false, "sorceress": true} {
		g := newRig(t)
		g.r.e.Tune.Route.KitRelaxMin = 30
		g.r.e.Tune.Town.BeltTrigger = 1
		w := task.World{Caster: caster, Potions: 2, KitPlan: &task.KitPlan{Healing: 6, HealingSlack: 1, Portals: 1}}
		g.r.relaxKit(&w, nil)
		g.clock.Sleep(90 * time.Minute)
		w = task.World{Caster: caster, Potions: 2, KitPlan: &task.KitPlan{Healing: 6, HealingSlack: 1, Portals: 1}}
		g.r.relaxKit(&w, nil)
		if w.KitPlan.Relax != 0 || g.r.kitRelax.logged {
			t.Fatalf("%s: relax=%d logged=%v with beltTrigger on, want 0 and false", name, w.KitPlan.Relax, g.r.kitRelax.logged)
		}
	}
}
