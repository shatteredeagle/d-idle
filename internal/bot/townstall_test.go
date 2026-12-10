package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// townStallRig puts the hero in town (area 1) with an active goal window armed at now.
func townStallRig(t *testing.T, class d2.Class) *rig {
	g := newRig(t)
	g.w.set(func(w *world) { w.area, w.class = 1, class })
	g.r.e.Tune.Bot.TownStallMin = 10
	g.r.poll()
	g.r.townStall(g.r.latest(), true)
	return g
}

func (g *rig) townStep(d time.Duration, active bool) {
	g.clock.Sleep(d)
	g.r.poll()
	g.r.townStall(g.r.latest(), active)
}

// A town stay with no progress: rung 1 at the window (cause line, trip dropped), rung 2 one window later (game
// forgotten), nothing before; progress or leaving town resets. Both classes.
func TestTownStallRungs(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := townStallRig(t, class)
		g.r.loop.trip = &trip{stage: 0}
		g.r.loop.cleared = map[int]bool{2: true}
		g.townStep(9*time.Minute, true)
		if g.r.loop.trip == nil || g.r.loop.townStallStage != 0 {
			t.Fatalf("%v: acted before the window", class)
		}
		g.townStep(2*time.Minute, true)
		if g.r.loop.trip != nil || g.r.loop.townStallStage != 1 || len(g.r.loop.cleared) != 1 {
			t.Fatalf("%v: rung 1 must drop the trip only (stage %d)", class, g.r.loop.townStallStage)
		}
		g.townStep(10*time.Minute, true)
		if g.r.loop.townStallStage != 2 || len(g.r.loop.cleared) != 0 {
			t.Fatalf("%v: rung 2 must forget the game (stage %d)", class, g.r.loop.townStallStage)
		}
	}
}

func TestTownStallResets(t *testing.T) {
	g := townStallRig(t, d2.Paladin)
	g.townStep(11*time.Minute, true)
	if g.r.loop.townStallStage != 1 {
		t.Fatal("rung 1 expected")
	}
	g.progress()
	g.townStep(time.Minute, true)
	if g.r.loop.townStallStage != 0 {
		t.Fatal("progress must reset the rungs")
	}
	g.townStep(11*time.Minute, false) // stopped or paused: never acts
	if g.r.loop.townStallStage != 0 {
		t.Fatal("inactive bot must not be touched")
	}
	g.w.set(func(w *world) { w.area = 2 })
	g.townStep(30*time.Minute, true) // in the field the watchdog is silent
	if g.r.loop.townStallStage != 0 {
		t.Fatal("not in town: silent")
	}
	g.r.e.Tune.Bot.TownStallMin = 0
	g.w.set(func(w *world) { w.area = 1 })
	g.townStep(time.Minute, true)
	g.townStep(60*time.Minute, true)
	if g.r.loop.townStallStage != 0 {
		t.Fatal("knob 0 = off")
	}
	_ = context.Background
}

func (g *rig) loopArrival(killed bool) {
	g.w.set(func(w *world) { w.area = 2 })
	g.clock.Sleep(time.Minute)
	g.r.poll()
	g.r.townLoop(g.r.latest(), true)
	if killed {
		g.r.obMu.Lock()
		g.r.ob.killXPAt = g.r.e.Clock.Now()
		g.r.obMu.Unlock()
	}
	g.w.set(func(w *world) { w.area = 1 })
	g.clock.Sleep(time.Minute)
	g.r.poll()
	g.r.townLoop(g.r.latest(), true)
}

// Card townloopguard: town arrivals with no kill, xp or quest step between them end at bot.townLoopTrips (the trip is dropped and
// its cooldown restarted); a kill between arrivals resets the count; knob 0 and an inactive goal are silent. Both classes.
func TestTownLoopGuard(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g := newRig(t)
		g.w.set(func(w *world) { w.area, w.class = 1, class })
		g.r.e.Tune.Bot.TownLoopTrips = 3
		g.r.poll()
		g.r.townLoop(g.r.latest(), true) // first look: arms
		g.r.loop.trip = &trip{stage: 1}
		g.loopArrival(false) // arrival 2 (count 1 armed at first? the first look in town is arrival 1)
		if g.r.loop.trip == nil {
			t.Fatalf("%v: acted at arrival 2", class)
		}
		g.loopArrival(false)
		if g.r.loop.trip != nil {
			t.Fatalf("%v: trip not dropped at arrival 3 (count %d)", class, g.r.loop.townLoopTrips)
		}
		if g.r.ob.lastTrip.IsZero() {
			t.Fatalf("%v: trip cooldown not restarted", class)
		}
		// a kill between arrivals resets the count
		g.r.loop.trip = &trip{stage: 1}
		g.loopArrival(true)
		g.loopArrival(true)
		g.loopArrival(true)
		if g.r.loop.trip == nil {
			t.Fatalf("%v: acted although the hero killed between the arrivals", class)
		}
		// knob 0: silent
		g.r.e.Tune.Bot.TownLoopTrips = 0
		for i := 0; i < 5; i++ {
			g.loopArrival(false)
		}
		if g.r.loop.trip == nil {
			t.Fatalf("%v: knob 0 acted", class)
		}
	}
}
