package bot

import (
	"context"
	"testing"
)

// A clean landing zone, or a target equal to it, still uses the portal.
func TestReturnToFieldPortalWhenLandingIsClean(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := reaskRig(t, cl)
			g.w.set(func(w *world) { w.level = 12; w.area = 9 })
			g.r.poll()
			g.w.set(func(w *world) { w.area = 1 })
			g.r.poll()
			if err := g.r.returnToField(context.Background(), 6, false); err != nil {
				t.Fatal(err)
			}
			if g.w.count("back 6") != 1 {
				t.Fatalf("calls: %v", g.w.log())
			}
		})
	}
}

// V live 2026-11-24 20:32Z: the field gate sent a trip from Catacombs 4 (Andariel's lair) to the first field; the portal still
// leads to the lair, 18 hostiles waited at it and the hero was dead in 11 s. A redirected trip walks. Both classes.
func TestReturnToFieldWalksWhenTheGateRedirected(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := reaskRig(t, cl)
			g.w.set(func(w *world) { w.level = 12; w.area = 9 })
			g.r.poll()
			g.w.set(func(w *world) { w.area = 1 })
			g.r.poll()
			if err := g.r.returnToField(context.Background(), 6, true); err != nil {
				t.Fatal(err)
			}
			if g.w.count("back 6") != 0 {
				t.Fatalf("took the portal to the zone the gate sent it away from: %v", g.w.log())
			}
		})
	}
}
