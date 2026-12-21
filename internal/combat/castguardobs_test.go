package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

// Card threatobs: the guard built from the static estimate is bounded by the damage observed, for two builds.
func TestPortalGuardObservedBoundTwoBuilds(t *testing.T) {
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	boss := guardMon(120)
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		p := &d2.Player{Class: cls, Difficulty: d2.Normal}
		hs := guardTargets(1, boss, true)
		g := castGuard(nil, bt, ct, p, hs)
		if b, _ := g.Blocked(1, 140); !b {
			t.Fatalf("%v: the static prior must refuse (precondition)", cls)
		}
		var tr resource.HitTrail
		t0 := time.Unix(2000, 0)
		tr.Add(t0, 140, false)
		g.ObsDps, g.ObsKnown = tr.Add(t0.Add(time.Second), 130, false) // 10 damage in 1 s
		if b, why := g.Blocked(1, 140); b {
			t.Errorf("%v: observed 10/s must allow: %s", cls, why)
		}
		g.ObsDps, g.ObsKnown = tr.Add(t0.Add(1500*time.Millisecond), 20, false) // heavy damage
		if b, _ := g.Blocked(1, 20); !b {
			t.Errorf("%v: heavy observed damage must still refuse", cls)
		}
	}
	if _, err := LookupProfile(d2.Class(42), ""); err == nil {
		t.Error("unknown class must be an error")
	}
}
