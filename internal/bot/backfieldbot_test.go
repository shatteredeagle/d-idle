package bot

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

func staleTown(g *rig) {
	g.town.armed.Store(true)
	g.town.backErr = func(int) {}
	g.town.backReturn = town.ErrPortalStale
}

// BackToField refuses a stale standing portal: the hero walks to the wanted zone and no portal landing follows.
func TestReturnToFieldStalePortalWalks(t *testing.T) {
	for _, cl := range reaskClasses {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := walkRig(t, cl, "")
			g.r.obMu.Lock()
			delete(g.r.avoid, 6)
			g.r.obMu.Unlock()
			staleTown(g)
			if err := g.r.returnToField(context.Background(), 6, false); err != nil {
				t.Fatal(err)
			}
			if g.w.count("back 6") != 1 { // the one refused call, which landed nowhere
				t.Fatalf("calls: %v", g.w.log())
			}
			if g.w.count("wp 6")+g.w.count("exit 6") == 0 {
				t.Fatalf("no walk: %v", g.w.log())
			}
			if s := g.r.poll(); s.Player.Area != 6 {
				t.Fatalf("area %d", s.Player.Area)
			}
		})
	}
}

// A too_weak walk after the refusal ends the trip with that refusal; no second portal try.
func TestReturnToFieldStalePortalTooWeakWalk(t *testing.T) {
	for _, cl := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(cl.String(), func(t *testing.T) {
			g, _ := walkRig(t, cl, "level too low")
			staleTown(g)
			err := g.r.returnToField(context.Background(), 6, false)
			if !errors.Is(err, errAreaGated) || !walkRefusedTooWeak(err) {
				t.Fatalf("want the too_weak refusal, got %v", err)
			}
			if g.w.count("back 6") != 1 {
				t.Fatalf("portal retried: %v", g.w.log())
			}
		})
	}
}

// A matching portal (no refusal) is taken as before.
func TestReturnToFieldMatchingPortalUnchanged(t *testing.T) {
	g, _ := walkRig(t, d2.Sorceress, "")
	g.r.obMu.Lock()
	delete(g.r.avoid, 6)
	g.r.obMu.Unlock()
	if err := g.r.returnToField(context.Background(), 6, false); err != nil || g.w.count("back 6") != 1 || g.w.count("wp 6")+g.w.count("exit 6") != 0 {
		t.Fatalf("err %v calls %v", err, g.w.log())
	}
}
