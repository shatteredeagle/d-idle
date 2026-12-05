package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// A level-up re-plan and a routine trip wait while a hostile is in the fight radius; survive, pause, player, area
// changes and emergency trips are on the allow-list (card engagefix E2, Y4). Run for a Paladin and a Sorceress.
func TestEngagedHoldsLevelReplanAndRoutineTrip(t *testing.T) {
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		g, _ := farmRig(t, 9, cl)
		g.r.spec = levelGoalControl().spec
		g.r.ob.stepLevel = 9
		g.w.set(func(w *world) { w.level = 10 })
		g.r.poll()
		s := g.r.latest()
		if why := g.r.replanCause(s, StateClearing); why != "character level changed" {
			t.Fatalf("%v: setup: cause %q", cl, why)
		}
		if g.r.heldReplan("character level changed", s, StateClearing) {
			t.Errorf("%v: held with nothing hostile near", cl)
		}
		g.w.addMonster(70, 1, 6, 0)
		g.r.poll()
		s = g.r.latest()
		if !g.r.heldReplan("character level changed", s, StateClearing) {
			t.Errorf("%v: level re-plan not held with a hostile 6 subtiles away", cl)
		}
		if g.r.heldReplan("area changed", s, StateClearing) {
			t.Errorf("%v: an area change must never wait", cl)
		}
		for _, c := range []preemptor{preSurvive, prePause, prePlayer, preAreaReplan, preEmergTrip, preStall} {
			if g.r.engagedHeld(c, s, StateClearing) {
				t.Errorf("%v: %s is on the allow-list but was held", cl, c)
			}
		}
		for _, c := range []preemptor{preLevelReplan, preRoutineTrip} {
			if !g.r.engagedHeld(c, s, StateClearing) {
				t.Errorf("%v: %s not held while engaged", cl, c)
			}
		}
		g.r.e.Tune.Bot.HoldEngaged = 0
		if g.r.heldReplan("character level changed", s, StateClearing) {
			t.Errorf("%v: knob off must restore the old behaviour", cl)
		}
	}
}

// The hold has a cap: after bot.engageHoldMaxSec of one engagement the re-plan goes ahead.
func TestEngagedHoldIsBounded(t *testing.T) {
	g, _ := farmRig(t, 9, d2.Paladin)
	g.w.addMonster(70, 1, 6, 0)
	g.r.poll()
	s := g.r.latest()
	if !g.r.engagedHeld(preLevelReplan, s, StateClearing) {
		t.Fatal("not held at the start")
	}
	g.r.e.Clock.Sleep(time120s(g.r))
	if g.r.engagedHeld(preLevelReplan, s, StateClearing) {
		t.Error("still held after the cap")
	}
}

func time120s(r *Runner) time.Duration {
	return time.Duration(r.e.Tune.Bot.EngageHoldMaxSec+1) * time.Second
}

// A Clear that killed something but left a hostile in reach is followed by another Clear, not by the walk to the drops
// (review P6/Y16). The knob off restores the old order. Paladin and Sorceress.
func TestSweepDefersLootWhileHostilesRemain(t *testing.T) {
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, hold := range []int{1, 0} {
			g := newRig(t)
			g.w.set(func(w *world) { w.area, w.class, w.bossImmune = 5, cl, true })
			g.w.addMonster(70, 1, 5, 0)  // dies to the fake Clear
			g.w.addMonster(71, 12, 8, 0) // an immune one survives it
			g.r.poll()
			g.r.e.Tune.Bot.HoldEngaged = hold
			if err := g.r.sweepPass(context.Background(), 5); err != nil {
				t.Fatal(err)
			}
			want := 1
			if hold == 1 {
				want = 0
			}
			if got := g.w.count("pickup"); got != want {
				t.Errorf("%v hold=%d: pickups %d, want %d", cl, hold, got, want)
			}
		}
	}
}
