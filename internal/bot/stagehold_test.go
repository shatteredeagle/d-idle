package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// The guard's emergency trip waits while the boss script's staging portal is open (its own retreat is the way to town)
// and life is at or above combat.potionEmergencyPct; below it, with no portal or no boss run it cancels as before.
func TestStagePortalHoldsEmergencyTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Necromancer} {
		for _, tc := range []struct {
			name         string
			bossRun, por bool
			life         int
			wantTrip     bool
		}{
			{"portal open, life 80: held", true, true, 80, false},
			{"portal open, life 29: critical, trip", true, true, 29, true},
			{"no portal: trip as before", true, false, 80, true},
			{"portal flag but no boss run: trip", false, true, 80, true},
		} {
			g, _ := kitField(t, 12, 0, true, 300)
			g.w.set(func(w *world) { w.class, w.life, w.maxL = class, tc.life, 100 })
			g.r.bossRun.Store(tc.bossRun)
			g.r.NoteStagePortal(tc.por)
			g.r.setLastTrip(g.e.Clock.Now().Add(-time.Hour))
			s, _ := g.w.snapshot()
			if _, emerg, ok := g.r.choresDue(s); !ok || !emerg {
				t.Fatalf("class %v %s: setup is not an emergency trip (ok %v emergency %v)", class, tc.name, ok, emerg)
			}
			if got := g.r.tripDueNow(s, StateClearing); got != tc.wantTrip {
				t.Errorf("class %v %s: tripDueNow %v, want %v", class, tc.name, got, tc.wantTrip)
			}
		}
	}
	g, _ := kitField(t, 12, 0, true, 300)
	g.r.bossRun.Store(true)
	g.r.NoteStagePortal(true)
	g.r.setBossRun(false)
	if g.r.bossPortal.Load() {
		t.Error("setBossRun(false) left the stage portal flag set")
	}
}
