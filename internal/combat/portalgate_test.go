package combat

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func earlyLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="combat early portal skipped"`) {
			out = append(out, l)
		}
	}
	return out
}

// Card portalgate: a fight (the hostiles of a nav yield are the same in-radius hostiles) below combat.portalEarlyPct with a
// scroll in the pack opens the portal, and each gate that stops it writes one line naming the gate, the life and the
// scroll count. Two builds.
func TestEarlyPortalGateLines(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		setup := func() (*harness, func(*testing.T) string) {
			h := dangerHarness(t, class, false)
			h.f.SetHardcore(false)
			h.s.stock(itHP1, 0, 3)
			for i := 0; i < 3; i++ {
				h.s.addMon(uint32(10+i), clsFallen, 108+float64(i), 99, 30, 5, 5) // in the fight radius, none adjacent
			}
			buf := logTo(h)
			return h, func(*testing.T) string { return strings.Join(earlyLines(buf.String()), "\n") }
		}
		low := func(h *harness) SafetyAction { return h.f.Safety(dangerSnap(h, 39, 132)) }

		h, lines := setup()
		if a := low(h); a != TownPortal {
			t.Fatalf("%v: nav-yield fight at 30 percent with a scroll: %v, want TownPortal", class, a)
		}
		if l := lines(t); l != "" {
			t.Errorf("%v: rule fired but logged a skip: %q", class, l)
		}

		for _, c := range []struct {
			gate string
			mod  func(*harness)
		}{
			{"no-portal-scroll", func(h *harness) { h.s.noTP = true }},
			{"portal-backoff", func(h *harness) { h.f.portalBackoff = h.f.now().Add(portalBackoff) }},
			{"staged", func(h *harness) { h.f.staged.Store(true); h.f.e.Tune.Boss.Behaviour = 1 }},
			{"not-in-fight", func(h *harness) { h.s.mons = nil }},
			{"cast-blocked", func(h *harness) {
				for i := 0; i < 9; i++ {
					h.s.addMon(uint32(30+i), clsFallen, 100.5, 100.5, 30, 5, 5)
				}
			}},
		} {
			h, lines := setup()
			c.mod(h)
			low(h)
			l := lines(t)
			if !strings.Contains(l, "gate="+c.gate+" ") || !strings.Contains(l, "life=29") || !strings.Contains(l, "scrolls=") {
				t.Errorf("%v gate %s: %q", class, c.gate, l)
			}
			low(h) // inside the gap: still one line
			if n := len(strings.Split(lines(t), "\n")); n != 1 {
				t.Errorf("%v gate %s: %d lines inside the gap", class, c.gate, n)
			}
			if c.gate == "cast-blocked" {
				continue // the sim moves the pack while the clock runs; the gap is covered by the other gates
			}
			h.s.advance(earlyPortalGap + time.Second)
			low(h)
			if n := len(strings.Split(lines(t), "\n")); n != 2 {
				t.Errorf("%v gate %s: %d lines after the gap, want 2", class, c.gate, n)
			}
		}
		// above the line nothing is logged
		h, lines = setup()
		h.s.noTP = true
		h.f.Safety(dangerSnap(h, 80, 132))
		if l := lines(t); l != "" {
			t.Errorf("%v: line above the early line: %q", class, l)
		}
	}
}
