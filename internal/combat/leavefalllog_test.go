package combat

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/env"
)

// leaveFall replacing a crowd verdict writes one 'leave-fall' line (from, to, canRetreat, hasPortal), rate limited per
// from/to pair; a verdict that can run writes nothing and Decide is unchanged by the logging (card leavefallog).
// Two life bars stand in for the Sorceress and the Paladin: the rule reads no class.
func TestLeaveFallLogLine(t *testing.T) {
	for _, max := range []int{300, 900} {
		// softcore, no potion, life 40, scroll but no step and a refused cast: card nopotion's abandon cannot run
		in := SafetyInput{Life: max * 40 / 100, Max: max, InFight: true, Adjacent: 8, HasPortal: true, Softcore: true, Tune: env.DefaultCombatTuning()}
		h := newHarness(t)
		buf := logTo(h)
		from, to, ok := LeaveFallNote(in)
		if !ok || from != CrowdAbandon || to != SafetyNone {
			t.Fatalf("max %d: note %v -> %v ok=%v", max, from, to, ok)
		}
		before := Decide(in)
		h.f.noteLeaveFall(in)
		h.f.noteLeaveFall(in)
		lines := leaveFallLines(buf.String())
		if len(lines) != 1 {
			t.Fatalf("max %d: %q", max, buf.String())
		}
		for _, w := range []string{"from=crowd-abandon", "to=none", "canRetreat=false", "hasPortal=true"} {
			if !strings.Contains(lines[0], w) {
				t.Errorf("max %d: %q lacks %s", max, lines[0], w)
			}
		}
		if Decide(in) != before || before != SafetyNone {
			t.Errorf("max %d: decision %v", max, before)
		}
		// card leavefall2: a none verdict is not written again after the short gap, only after leaveFallNoneGap
		h.f.diagMu.Lock()
		k := "leaveFall/crowd-abandon/none"
		h.f.evidAt[k] = h.f.evidAt[k].Add(-leaveFallGap - time.Second)
		h.f.diagMu.Unlock()
		h.f.noteLeaveFall(in)
		if n := len(leaveFallLines(buf.String())); n != 1 {
			t.Errorf("max %d: %d lines after the short gap", max, n)
		}
		h.f.diagMu.Lock()
		h.f.evidAt[k] = h.f.evidAt[k].Add(-leaveFallNoneGap - time.Second)
		h.f.diagMu.Unlock()
		h.f.noteLeaveFall(in)
		if n := len(leaveFallLines(buf.String())); n != 2 {
			t.Errorf("max %d: %d lines after the gap", max, n)
		}
		// a step exists: the verdict runs, nothing is logged
		in.CanRetreat = true
		h.f.evidAt = nil
		h.f.noteLeaveFall(in)
		if n := len(leaveFallLines(buf.String())); n != 2 {
			t.Errorf("max %d: logged a verdict that runs", max)
		}
	}
}

func leaveFallLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "combat leave-fall") {
			out = append(out, l)
		}
	}
	return out
}
