package bot

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
)

func TestPortalOpenedRecognisesBothErrors(t *testing.T) {
	if portalOpened(nil) || portalOpened(fmt.Errorf("exit to X: %w", context.Canceled)) {
		t.Fatal("an unrelated error is no portal")
	}
	for _, err := range []error{ErrPortalOpened, fmt.Errorf("exit to Catacombs Level 1: %w", combat.ErrTownPortal)} {
		if !portalOpened(err) {
			t.Fatalf("%v not recognised", err)
		}
	}
}

// A nav fight on a travel walk returns combat.ErrTownPortal unmapped (docs/probes/sorceress-deaths-2026-12-18.md row 1):
// the step must start the emergency trip (enter the portal), not count a failure and start failFight beside the portal.
func TestTravelPortalErrorStartsEmergencyTripForTwoBuilds(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := campaignRig(t, &fakeQuests{}, 12)
		g.mover.exitErr = fmt.Errorf("fight on the way: %w", combat.ErrTownPortal)
		g.w.set(func(w *world) { w.area, w.class = 9, class })
		g.r.poll()
		acts := taskActs{r: g.r, c: control{goal: &goals.Goal{}}}
		err := acts.Travel(context.Background(), 3)
		if err == nil {
			t.Fatalf("%v: travel succeeded", class)
		}
		if g.r.loop.task.err == nil || !portalOpened(g.r.loop.task.err) {
			t.Fatalf("%v: portal not remembered for r.do: %v", class, g.r.loop.task.err)
		}
		if g.r.loop.failures != 0 {
			t.Fatalf("%v: counted as a failure", class)
		}
	}
}

// r.do on an unmapped combat portal error: emergency trip, no failure count, no failFight sweep.
func TestDoStartsEmergencyTripOnUnmappedPortalError(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := campaignRig(t, &fakeQuests{}, 12)
		g.w.set(func(w *world) { w.area, w.class = 9, class })
		g.r.poll()
		g.w.addMonster(7, 10, 5, 0)
		g.w.addMonster(8, 11, 5, 0)
		g.w.addMonster(9, 12, 5, 0)
		ok := g.r.do(context.Background(), control{goal: &goals.Goal{}}, StateTraveling, "travel", 0, "travel", func(context.Context) error {
			return &legFault{err: fmt.Errorf("exit to Catacombs Level 1: %w", combat.ErrTownPortal)}
		})
		l := &g.r.loop
		if ok || l.trip == nil || !l.trip.emergency || l.failures != 0 {
			t.Fatalf("%v: ok=%v trip=%+v failures=%d", class, ok, l.trip, l.failures)
		}
		if g.w.count("clear") != 0 {
			t.Fatalf("%v: a sweep started beside the open portal: %s", class, g.w.log())
		}
	}
}
