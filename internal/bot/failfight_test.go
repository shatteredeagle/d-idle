package bot

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/nav"
)

// Card monkgate (job 20261206-183352-61d8d-c306c6): the walk to the Outer Cloister failed at the Monastery Gate arrival with
// 5 to 16 Dark Stalkers around and the failure path slept bot.noExitCoolSec among them; 11 deaths. A failed field step with
// bot.failFightN hostiles near fights in place before the wait; below the count, in town or with the knob 0 it waits as
// before. The failure count survives the sweep (escalation still comes). Two classes: the rule is class generic.
func TestFailedStepFightsBeforeTheWait(t *testing.T) {
	noExit := fmt.Errorf("exit to Outer Cloister: %w: level 27 from 26", nav.ErrNoExit)
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		pack := func(n int) *rig {
			g := newRig(t)
			g.w.class = cl
			g.w.set(func(w *world) { w.area = 26 })
			for i := 0; i < n; i++ {
				g.w.addMonster(uint32(900+i), 10, 2+i, 1) // class 10: a killable monster of the fake catalog (the live pack was Dark Stalkers, class 45)
			}
			g.r.poll()
			return g
		}
		g := pack(5)
		g.r.loop.failures = 1
		g.r.fail(context.Background(), g.r.control(), "travel to Catacombs Level 3", noExit)
		if g.w.count("clear ") != 1 {
			t.Fatalf("class %v: 5 hostiles near a failed step: want one sweep before the wait: %v", cl, g.w.log())
		}
		if g.r.loop.failures != 2 {
			t.Fatalf("class %v: failure count %d after the sweep, want 2", cl, g.r.loop.failures)
		}
		if g.r.loop.failFighting {
			t.Fatalf("class %v: the re-entry flag stayed set", cl)
		}

		g = pack(2)
		g.r.fail(context.Background(), g.r.control(), "travel to Catacombs Level 3", noExit)
		if g.w.count("clear ") != 0 {
			t.Fatalf("class %v: 2 hostiles (below bot.failFightN %d) fought: %v", cl, g.r.e.Tune.Bot.FailFightN, g.w.log())
		}

		g = pack(5)
		g.r.e.Tune.Bot.FailFightN = 0
		g.r.fail(context.Background(), g.r.control(), "travel to Catacombs Level 3", noExit)
		if g.w.count("clear ") != 0 {
			t.Fatalf("class %v: knob 0 still fought", cl)
		}

		g = pack(5)
		g.w.set(func(w *world) { w.area = 1 })
		g.r.poll()
		g.r.fail(context.Background(), g.r.control(), "travel to Catacombs Level 3", noExit)
		if g.w.count("clear ") != 0 {
			t.Fatalf("class %v: fought in town", cl)
		}
	}
}

// Card softleave2: under the leave line the failed step does not sweep (the exit is about to happen); a softcore hero with a
// tome never answers Chicken, so the same pack with the fighter answering none (back-off) still sweeps. Two classes.
func TestFailFightSkipsUnderTheLeaveLine(t *testing.T) {
	noExit := fmt.Errorf("exit to Outer Cloister: %w: level 27 from 26", nav.ErrNoExit)
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, c := range []struct {
			name  string
			ask   SafetyAction
			sweep bool
		}{
			{"hardcore chicken", SafetyChicken, false},
			{"softcore town portal", SafetyTownPortal, false},
			{"crowd abandon", SafetyCrowdAbandon, false},
			{"softcore backed off", SafetyNone, true},
		} {
			g := newRig(t)
			g.w.class = cl
			g.w.set(func(w *world) { w.area = 26 })
			for i := 0; i < 5; i++ {
				g.w.addMonster(uint32(900+i), 10, 2+i, 1)
			}
			g.fight.safety = func(*d2.Snapshot) SafetyAction { return c.ask }
			g.r.poll()
			g.r.fail(context.Background(), g.r.control(), "travel to Catacombs Level 3", noExit)
			if got := g.w.count("clear ") != 0; got != c.sweep {
				t.Fatalf("class %v, %s: swept=%v want %v: %v", cl, c.name, got, c.sweep, g.w.log())
			}
		}
	}
}
