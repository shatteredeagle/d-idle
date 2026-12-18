package bot

import (
	"context"
	"errors"
	"testing"
)

// A trip whose return zone is the one it left, and the route guard refuses that zone for the kit, does not take the
// portal back (review fbrecover finding 4). Two classes; the control case below shows an open zone still uses the portal.
func TestReturnToFieldNeverPortalsIntoAGuardedZone(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g := campaignRig(t, &fakeQuests{}, 14)
			g.w.set(func(w *world) { w.class = cl; w.area = 21 })
			g.r.poll()
			g.w.set(func(w *world) { w.area = 1 })
			g.r.poll() // 21 -> town alive: the portal leads to the Forgotten Tower
			if g.r.portalIntoGuard(21) == "" {
				t.Fatal("the rig's hero is not held by the tower guard")
			}
			err := g.r.returnToField(context.Background(), 21, false)
			if !errors.Is(err, errAreaGated) {
				t.Fatalf("want a route guard refusal, got %v", err)
			}
			if g.w.count("back 21") != 0 {
				t.Fatalf("took the portal into the guarded zone: %v", g.w.log())
			}
		})
	}
}

func TestPortalIntoGuardOnlyForTheZoneLeft(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g := campaignRig(t, &fakeQuests{}, 14)
			g.w.set(func(w *world) { w.class = cl; w.area = 21 })
			g.r.poll()
			g.w.set(func(w *world) { w.area = 1 })
			g.r.poll()
			if why := g.r.portalIntoGuard(3); why != "" { // another zone: the other rules decide
				t.Fatalf("zone not left: %q", why)
			}
			if why := g.r.portalIntoGuard(0); why != "" {
				t.Fatalf("level 0: %q", why)
			}
		})
	}
}
