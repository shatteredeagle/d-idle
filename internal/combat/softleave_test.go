package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Card softleave (owner decision 2026-12-18): a softcore hero at the chicken line with no potion never leaves the game
// while the pack holds a usable portal item, whatever made the portal unusable; hardcore keeps today's leave. Two builds.
func TestSoftcoreNeverLeavesWithATome(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		build := func(hardcore, tome, hostile bool) (*harness, *d2.Snapshot) {
			h := dangerHarness(t, class, false)
			h.f.SetHardcore(hardcore)
			h.s.noTP = !tome
			if hostile {
				h.s.addMon(10, clsFallen, 108, 99, 30, 5, 5)
			}
			return h, dangerSnap(h, 20, 115) // 17 percent: under the chicken line, belt empty
		}

		// softcore, tome, nothing hostile in the fight radius: the portal (the old rule left the game)
		h, snap := build(false, true, false)
		if a := h.f.Safety(snap); a != TownPortal {
			t.Errorf("%v softcore, tome, no hostile: %v, want TownPortal", class, a)
		}
		// softcore, tome, hostile near, portal backed off: fight on, never Chicken
		h, snap = build(false, true, true)
		h.f.portalBackoff = h.f.now().Add(portalBackoff)
		if a := h.f.Safety(snap); a == Chicken {
			t.Errorf("%v softcore backed off with a tome left the game", class)
		}
		// softcore, no tome: the reflex still leaves (the last resort)
		h, snap = build(false, false, true)
		if a := h.f.Safety(snap); a != Chicken {
			t.Errorf("%v softcore with no tome: %v, want Chicken", class, a)
		}
		// hardcore keeps today's rule: the same backed-off state still leaves
		h, snap = build(true, true, true)
		h.f.portalBackoff = h.f.now().Add(portalBackoff)
		if a := h.f.Safety(snap); a != Chicken {
			t.Errorf("%v hardcore backed off: %v, want Chicken (today's rule)", class, a)
		}
	}
}

// A failed cast (all tries) in softcore with a tome keeps the game and sets the back-off; hardcore and softcore without a tome
// leave, as before.
func TestFailedCastSoftKeepsTome(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			hardcore, tome, keeps bool
		}{{false, true, true}, {true, true, false}} {
			h := dangerHarness(t, class, false)
			h.f.SetHardcore(c.hardcore)
			h.s.noTP = !c.tome
			if got := h.f.softKeepsTome(); got != c.keeps {
				t.Errorf("%v hardcore=%v tome=%v: softKeepsTome %v, want %v", class, c.hardcore, c.tome, got, c.keeps)
			}
			h.f.setPortalBackoff()
			if !h.f.portalBackedOff() {
				t.Errorf("%v: setPortalBackoff did not back off", class)
			}
		}
	}
}
