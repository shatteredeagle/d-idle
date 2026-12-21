package combat

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// A blocked cast writes one evidence line with the guard's inputs and estimated loss, once per 8 s, for a caster and a
// melee class; the decision is the same with and without the line, and the count rule (mode 0) logs it with no estimate.
func TestPortalGuardBlockedEvidenceTwoBuilds(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		h := newHarness(t)
		buf := logTo(h)
		a, in := portalDecision(cls, 1, 200, guardTargets(1, guardMon(120), true))
		if a == TownPortal {
			t.Fatalf("%v: guard did not block", cls)
		}
		h.f.noteCastGuard(EmitterGuard, in, a)
		got := evidenceLines(buf.String(), "portalGuard")
		if len(got) != 1 {
			t.Fatalf("%v: %q", cls, buf.String())
		}
		for _, w := range []string{"outcome=blocked", "adjacent=1", "incoming=", "loss=", "limit=", "exposureMs=", "dmgKnown=true", "life=50", "mode=1"} {
			if !strings.Contains(got[0], w) {
				t.Errorf("%v: %q lacks %s", cls, got[0], w)
			}
		}
		if strings.Contains(got[0], "loss=0 ") {
			t.Errorf("%v: no estimated loss: %q", cls, got[0])
		}
		if a2 := Decide(in); a2 != a {
			t.Errorf("%v: decision moved %v -> %v", cls, a, a2)
		}
		// rate limit: same reason inside 8 s is silent, after 8 s it writes again
		h.f.noteCastGuard(EmitterGuard, in, a)
		if n := len(evidenceLines(buf.String(), "portalGuard")); n != 1 {
			t.Errorf("%v: %d lines inside the gap", cls, n)
		}
		h.f.diagMu.Lock()
		h.f.evidAt["portalGuard/blocked"] = h.f.evidAt["portalGuard/blocked"].Add(-earlyPortalGap - time.Second)
		h.f.diagMu.Unlock()
		h.f.noteCastGuard(EmitterGuard, in, a)
		if n := len(evidenceLines(buf.String(), "portalGuard")); n != 2 {
			t.Errorf("%v: %d lines after the gap", cls, n)
		}

		// count rule: blocked by adjacent count, no damage terms, loss 0
		h2 := newHarness(t)
		buf2 := logTo(h2)
		a, in = portalDecision(cls, 0, 200, guardTargets(resource.CastAdjacentMax, guardMon(3), false))
		h2.f.noteCastGuard(EmitterGuard, in, a)
		got = evidenceLines(buf2.String(), "portalGuard")
		if a == TownPortal || len(got) != 1 || !strings.Contains(got[0], "loss=0") || !strings.Contains(got[0], "mode=0") {
			t.Errorf("%v mode 0: action %v %q", cls, a, buf2.String())
		}
	}
}
