package bot

import (
	"sync/atomic"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

type fakeCapGate struct{ parked atomic.Bool }

func (f *fakeCapGate) Tick(bool) bool { return f.parked.Load() }

// Parked, the hero goes home and idles in town (no field work); when the gate opens the plan continues. Two classes.
func TestPlayCapParksInTownAndResumes(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := pauseRig(t, class, 2)
		gate := &fakeCapGate{}
		g.r.SetPlayCap(gate)
		g.run()
		g.r.Start(reach(10))
		g.waitFor("exploring", func() bool { return g.w.count("explore") > 0 })
		gate.parked.Store(true)
		g.waitFor("in town", func() bool { return g.inTown() && g.w.count("totown") > 0 })
		time.Sleep(50 * time.Millisecond)
		n := g.w.count("explore")
		time.Sleep(100 * time.Millisecond)
		if g.w.count("explore") != n || !g.inTown() {
			t.Fatalf("%v: the parked hero worked in the field", class)
		}
		if g.r.State() == StatePaused {
			t.Fatalf("%v: the cap must idle, not use the player's pause", class)
		}
		gate.parked.Store(false)
		g.waitFor("plan continues", func() bool { return g.w.count("explore") > n })
		g.finish()
	}
}

// No gate (a measured run) never parks.
func TestPlayCapNilGateIsInert(t *testing.T) {
	g := pauseRig(t, d2.Sorceress, 2)
	g.r.SetPlayCap(nil)
	g.run()
	g.r.Start(reach(10))
	g.waitFor("exploring", func() bool { return g.w.count("explore") > 2 })
	g.finish()
}
