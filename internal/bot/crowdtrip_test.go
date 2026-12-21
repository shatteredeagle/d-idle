package bot

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// crowdRig: a hero in a field with a crowd, no potions, a portal that never opens, the fighter calling crowd-abandon on
// every look. ignoreCtx makes the way home a call that never looks at its context (the live stall, task crowdtrip).
func crowdRig(t *testing.T, class d2.Class, ignoreCtx bool, mutate ...func(*Config, *Deps, *env.Tuning)) (*rig, *atomic.Int64) {
	g := failsafeRig(t, append([]func(*Config, *Deps, *env.Tuning){func(c *Config, d *Deps, tu *env.Tuning) {
		c.StuckAfterSec, c.TownTimeoutSec = 240, 100000
		c.StateStuckSec = map[string]int{"resupplying": 240}
	}}, mutate...)...)
	g.w.set(func(w *world) { w.area = 2; w.class = class; w.life, w.maxL = 66, 100 })
	for i := 0; i < 12; i++ {
		g.w.addMonster(uint32(100+i), 5, 5+i, 5)
	}
	g.fight.safety = func(s *d2.Snapshot) SafetyAction {
		if s.Player.InTown() {
			return SafetyNone
		}
		return SafetyCrowdAbandon
	}
	var calls atomic.Int64
	if ignoreCtx {
		g.r.d.Town = ctxBlindTown{fakeTown: g.town, calls: &calls, clock: g.e.Clock, w: g.w}
	} else {
		g.town.toTownBlock = true
	}
	return g, &calls
}

// ctxBlindTown: ToTown loops on the bot clock until the hero is in town and never looks at its context.
type ctxBlindTown struct {
	*fakeTown
	calls *atomic.Int64
	clock interface{ Sleep(time.Duration) }
	w     *world
}

func (t ctxBlindTown) ToTown(context.Context) error {
	t.calls.Add(1)
	for i := 0; i < 2000000; i++ { // bounded so a failing test ends
		if s, _ := t.w.snapshot(); s.Player.InTown() {
			return nil
		}
		t.clock.Sleep(100 * time.Millisecond)
	}
	return nil
}

// The root cause (V in the rig, U live): the watchdog cancels an action that never looks at its context, nothing
// escalates and the hero stands in the crowd. The breaker acts from the guard whatever the action does.
func TestCrowdTripBreakerWithCtxBlindWay(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, calls := crowdRig(t, class, true)
		g.w.belt()
		g.fight.onAct = func(a SafetyAction) {
			if a == SafetyChicken {
				g.w.set(func(w *world) { w.area = 1 }) // the exit ends the stall
			}
		}
		g.r.Start(farm("Blood Moor"))
		start := g.clock.Now()
		done := make(chan struct{})
		go func() {
			defer close(done)
			g.r.runAction(context.Background(), g.r.control().gen, StateResupplying, "Going to town (crowd abandon)", 0, g.r.d.Town.ToTown)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Minute):
			t.Fatalf("class %v: the blind way home was never released; calls=%d stuck=%q", class, calls.Load(), g.r.Health().StuckReason)
		}
		if d := g.clock.Now().Sub(start); d < 10*time.Minute {
			t.Fatalf("class %v: breaker fired after %v, before the 10 minute window", class, d)
		}
		if g.w.count("act chicken") != 1 {
			t.Fatalf("class %v: %s", class, g.w.log())
		}
	}
}

func TestCrowdTripBreakerWindowAndKnob(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, minutes := range []int{10, 0} {
			g, _ := crowdRig(t, class, false, func(c *Config, d *Deps, tu *env.Tuning) { tu.Bot.CrowdTripBreakMin = minutes })
			g.w.belt()
			g.r.Start(farm("Blood Moor"))
			g.r.setState(StateResupplying, "Going to town (crowd abandon)")
			g.observeAt(g.clock.Now())
			fired := func() bool { return g.r.crowdBreak(g.clock.Now()) }
			if fired() {
				t.Fatal("fired at once")
			}
			g.e.Clock.Sleep(9 * time.Minute)
			if fired() {
				t.Fatalf("class %v: fired at 9 minutes", class)
			}
			// progress inside the window restarts it
			g.r.obMu.Lock()
			g.r.ob.killXPAt = g.clock.Now()
			g.r.obMu.Unlock()
			g.e.Clock.Sleep(2 * time.Minute)
			if fired() {
				t.Fatalf("class %v: fired 2 minutes after a kill", class)
			}
			g.e.Clock.Sleep(9 * time.Minute)
			got := fired()
			if got != (minutes > 0) {
				t.Fatalf("class %v knob %d: fired=%v", class, minutes, got)
			}
			if minutes == 0 && g.w.count("act") != 0 {
				t.Fatal("knob 0 acted")
			}
			if minutes > 0 && g.w.count("act chicken") != 1 {
				t.Fatalf("want one chicken exit (no scroll carried): %s", g.w.log())
			}
		}
	}
}
