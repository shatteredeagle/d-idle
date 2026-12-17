package bot

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
)

// brokehero2 (TASK-74821): a hero with no town portal and gold below the kit price is not sent through a town portal hop
// to reach a waypoint-only area, and the failsafe ladder does not replay itself for an identical failure after a pause.
// Both rules read data only (Tune.Resource.RecoveryKitGold, the item catalog, the route graph), no class.

var brokeBuilds = []d2.Class{d2.Sorceress, d2.Paladin}

// brokeTravelRig stands the hero in Blood Moor (2) with no walk to Black Marsh (6) from there, while the act town (1) still
// reaches it. The hero held a scroll until a moment ago, so the portal verdict (debounced) still says "has portal".
func brokeTravelRig(t *testing.T, class d2.Class, gold int) *rig {
	t.Helper()
	g := newRig(t)
	g.mover.routeFn = func(from, to int) ([]int, error) {
		if from == 2 && to == 6 {
			return nil, errors.New("no route")
		}
		if from == to {
			return nil, nil
		}
		return []int{to}, nil
	}
	scroll := d2.Unit{ID: 900, Addr: 100, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}}
	g.w.set(func(w *world) {
		w.area, w.class, w.level, w.gold0 = 2, class, 12, gold
		w.items = append(w.items, scroll)
	})
	g.r.poll()
	if !g.r.resInput(g.r.latest()).HasTP {
		t.Fatal("setup: the hero should hold a portal scroll")
	}
	g.w.set(func(w *world) { // the last scroll is used up
		var keep []d2.Unit
		for _, u := range w.items {
			if u.Class != 5 {
				keep = append(keep, u)
			}
		}
		w.items = keep
	})
	g.r.poll()
	return g
}

func TestBrokeHeroNoPortalHopToWaypointArea(t *testing.T) {
	for _, class := range brokeBuilds {
		t.Run(class.String(), func(t *testing.T) {
			g := brokeTravelRig(t, class, 5)
			err := g.r.travelTo(context.Background(), 6)
			var ref *Refused
			if !errors.As(err, &ref) || ref.Need != "needs_gold_farm" {
				t.Fatalf("want a gold refusal, got %v", err)
			}
			if n := g.w.count("totown"); n != 0 {
				t.Fatalf("a hero with no portal and no gold tried the portal %d times: %s", n, g.w.log())
			}
			if g.r.otherWay(g.r.latest(), 2, 6) {
				t.Fatal("otherWay offers the portal hop to a broke hero")
			}
		})
	}
}

// With gold for the kit the old behaviour stands: the hop is tried.
func TestRichHeroNoPortalStillTriesTheHop(t *testing.T) {
	for _, class := range brokeBuilds {
		t.Run(class.String(), func(t *testing.T) {
			g := brokeTravelRig(t, class, 5000)
			_ = g.r.travelTo(context.Background(), 6)
			if n := g.w.count("totown"); n == 0 {
				t.Fatalf("a hero with gold never tried the portal: %s", g.w.log())
			}
		})
	}
}

// The failing target stays skipped for the whole pause and a skip after it, so the ladder does not replay the same
// failing travel when a virtual pause ends in seconds of wall time.
func TestPauseKeepsTheFailingTargetSkipped(t *testing.T) {
	for _, class := range brokeBuilds {
		t.Run(class.String(), func(t *testing.T) {
			g := soakyRig(t, 2)
			g.w.set(func(w *world) { w.class = class })
			a := g.r.safeFarmArea(g.r.latest()) + 1
			g.r.Start(reach(10))
			g.r.ob.targetArea = a
			for i := 0; i < 8 && !g.r.isSelfPaused(); i++ {
				g.r.escalate(context.Background(), g.r.control(), "no progress in state travelling", errStuck)
				g.r.ob.targetArea = a
			}
			if !g.r.isSelfPaused() {
				t.Fatal("the ladder never reached the pause")
			}
			wait := failsafeRetry // the first pause of a streak
			if left := g.r.avoid[a].Sub(g.clock.Now()); left < wait {
				t.Fatalf("target skipped for %v, want at least the pause %v", left, wait)
			}
		})
	}
}
