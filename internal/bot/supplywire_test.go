package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Card supplywire: the bot reads the belt trigger through town.SupplyPolicy. With town.classSupply 0 every class reads the
// global town.beltTrigger; with 1 the Barbarian, Amazon and Necromancer rows turn it off and the other classes keep it.
func TestBeltTriggerReadsClassSupply(t *testing.T) {
	snap := func(c d2.Class) *d2.Snapshot { return &d2.Snapshot{Player: &d2.Player{Class: c}} }
	for _, c := range []struct {
		class d2.Class
		on    bool // the class row turns the trigger off while classSupply is 1
	}{{d2.Paladin, false}, {d2.Sorceress, false}, {d2.Barbarian, true}, {d2.Amazon, true}, {d2.Necromancer, true}} {
		for _, knob := range []int{0, 1} {
			g := newRig(t)
			g.r.e.Tune.Town.BeltTrigger = 1
			g.r.e.Tune.Town.ClassSupply = knob
			want := !(knob == 1 && c.on)
			if got := g.r.beltTrigger(snap(c.class)); got != want {
				t.Errorf("%s classSupply %d: beltTrigger %v, want %v", c.class, knob, got, want)
			}
		}
	}
	g := newRig(t)
	g.r.e.Tune.Town.BeltTrigger = 1
	if !g.r.beltTrigger(nil) || !g.r.beltTrigger(&d2.Snapshot{}) {
		t.Error("no snapshot or player must read the global knob")
	}
}

// With classSupply 1 the Barbarian self-heals (relax) as with the trigger off, the Paladin stays a no-op under the global trigger.
func TestRelaxKitFollowsClassSupply(t *testing.T) {
	for class, relaxes := range map[d2.Class]bool{d2.Barbarian: true, d2.Paladin: false} {
		g := newRig(t)
		g.r.e.Tune.Route.KitRelaxMin = 30
		g.r.e.Tune.Town.BeltTrigger = 1
		g.r.e.Tune.Town.ClassSupply = 1
		s := &d2.Snapshot{Player: &d2.Player{Class: class}}
		mk := func() task.World {
			return task.World{Potions: 2, KitPlan: &task.KitPlan{Healing: 6, HealingSlack: 1, Portals: 1}}
		}
		w := mk()
		g.r.relaxKit(&w, s)
		g.clock.Sleep(90 * time.Minute)
		w = mk()
		g.r.relaxKit(&w, s)
		if got := w.KitPlan.Relax != 0; got != relaxes {
			t.Errorf("%s: relax=%d, want relaxing %v", class, w.KitPlan.Relax, relaxes)
		}
	}
}
