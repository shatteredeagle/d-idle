package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

func decisionLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="combat decision"`) {
			out = append(out, l)
		}
	}
	return out
}

// Card decisionlog: an acting verdict writes one `combat decision` line with its action, rule and inputs, a repeat inside
// the gap writes none, and a quiet look writes none. Two builds; logging only (the verdict is the one TestEarlyPortalGateLines pins).
func TestDecisionLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class, false)
		h.f.SetHardcore(false)
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 3; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 108+float64(i), 99, 30, 5, 5)
		}
		buf := logTo(h)
		if a := h.f.Safety(dangerSnap(h, 80, 132)); a != SafetyNone {
			t.Fatalf("%v: healthy look answered %v", class, a)
		}
		if n := len(decisionLines(buf.String())); n != 0 {
			t.Fatalf("%v: %d decision lines for a quiet look", class, n)
		}
		a := h.f.Safety(dangerSnap(h, 39, 132))
		if a == SafetyNone {
			t.Fatalf("%v: low life in a fight answered none", class)
		}
		ls := decisionLines(buf.String())
		if len(ls) != 1 {
			t.Fatalf("%v: %d decision lines, want 1: %v", class, len(ls), ls)
		}
		for _, want := range []string{"action=" + a.String(), "rule=", "life_pct=", "hp=", "rv=", "mp=", "hostiles=", "guard_mode=", "guard_blocked=", "emitter="} {
			if !strings.Contains(ls[0], want) {
				t.Errorf("%v: line lacks %q: %s", class, want, ls[0])
			}
		}
		h.f.Safety(dangerSnap(h, 39, 132)) // same verdict inside the gap
		if n := len(decisionLines(buf.String())); n != 1 {
			t.Errorf("%v: %d lines after a repeat inside the gap, want 1", class, n)
		}
		h.s.advance(decisionGap + 1)
		h.f.Safety(dangerSnap(h, 39, 132))
		if n := len(decisionLines(buf.String())); n != 2 {
			t.Errorf("%v: %d lines after the gap, want 2", class, n)
		}
	}
}
