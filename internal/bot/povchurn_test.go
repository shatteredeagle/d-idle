package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// povchurn proof (PASS/FAIL, offline): a futile town visit (no potion, no gold growth) must not be followed by a field
// trip trigger while the hero stays poor, for both builds; gold for a potion, the trip window, or a survival life line
// lifts the hold. FAIL before the fix: the latch dropped at once outside town, so the trip fired again within seconds.
func TestPovertyChurnFieldHold(t *testing.T) {
	for _, tc := range []struct {
		name  string
		class d2.Class
		level int
		gold  int
	}{{"sorceress", d2.Sorceress, 6, 36}, {"barbarian", d2.Barbarian, 12, 36}} {
		g := newRig(t)
		g.w.set(func(w *world) { w.level, w.area, w.gold0 = tc.level, 1, tc.gold })
		g.w.belt()
		g.r.setLastTrip(g.e.Clock.Now().Add(-time.Hour))
		snap := func() *d2.Snapshot {
			s, _ := g.w.snapshot()
			s.Player.Class = tc.class
			return s
		}
		s := snap()
		g.r.noteTownFutile(&trip{startBasis: g.r.resInput(s).Gold}, s)
		g.w.set(func(w *world) { w.area = 2 }) // left town for the field
		if s = snap(); s.Player.InTown() {
			t.Fatalf("%s: still in town", tc.name)
		}
		if !g.r.townLatched(s) {
			t.Errorf("%s: a futile visit must hold the trip trigger in the field", tc.name)
		}
		g.e.Clock.Sleep(5 * time.Second)
		if !g.r.townLatched(snap()) {
			t.Errorf("%s: hold lost after 5 s", tc.name)
		}
		g.w.set(func(w *world) { w.gold0 += 40 })
		if g.r.townLatched(snap()) {
			t.Errorf("%s: gold for a potion must lift the hold", tc.name)
		}
		// window expiry
		g.w.set(func(w *world) { w.gold0 = tc.gold })
		s = snap()
		g.r.noteTownFutile(&trip{startBasis: tc.gold}, func() *d2.Snapshot { x := snap(); x.Player.Area = 1; return x }())
		g.e.Clock.Sleep(time.Duration(g.e.Tune.Resource.TripWindowMin)*time.Minute + time.Second)
		if g.r.townLatched(snap()) {
			t.Errorf("%s: hold must end with the trip window", tc.name)
		}
	}
}
