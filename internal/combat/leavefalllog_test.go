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

// Card leavefall3: one 'leave-episode' line per crowd episode with no action, however often the none verdict repeats;
// a new episode starts after leaveEpisodeQuiet without one. Two life bars stand in for two builds; no class is read.
func TestLeaveEpisodeCountsEpisodes(t *testing.T) {
	for _, max := range []int{300, 900} {
		in := SafetyInput{Life: max * 40 / 100, Max: max, InFight: true, Adjacent: 8, HasPortal: true, Softcore: true, Tune: env.DefaultCombatTuning()}
		h := newHarness(t)
		buf := logTo(h)
		count := func() int { return strings.Count(buf.String(), "combat leave-episode") }
		for i := 0; i < 50; i++ {
			h.f.noteLeaveFall(in)
		}
		if n := count(); n != 1 {
			t.Fatalf("max %d: %d episode lines for one crowd", max, n)
		}
		// the verdict keeps repeating inside the quiet window: still one episode
		h.f.diagMu.Lock()
		h.f.evidAt[leaveEpisodeKey] = h.f.evidAt[leaveEpisodeKey].Add(-leaveEpisodeQuiet / 2)
		h.f.diagMu.Unlock()
		h.f.noteLeaveFall(in)
		if n := count(); n != 1 {
			t.Fatalf("max %d: %d lines inside the quiet window", max, n)
		}
		h.f.diagMu.Lock()
		h.f.evidAt[leaveEpisodeKey] = h.f.evidAt[leaveEpisodeKey].Add(-leaveEpisodeQuiet - time.Second)
		h.f.diagMu.Unlock()
		h.f.noteLeaveFall(in)
		if n := count(); n != 2 {
			t.Fatalf("max %d: %d lines for two episodes", max, n)
		}
	}
}

// A ready potion goes before an abandon below the normal drink line even when not surrounded (card leavefall3).
func TestCrowdAbandonDrinksFirstBelowDrinkLine(t *testing.T) {
	for _, max := range []int{100, 300} {
		in := crowdIn(50, 16, 0, func(in *SafetyInput) { in.Max = max; in.Life = max * 50 / 100 })
		if a := Decide(in); a != DrinkLife {
			t.Errorf("max %d life 50: %v, want drink", max, a)
		}
		in.Life = max * 60 / 100 // above the normal line, below the crowd line, not surrounded: abandon as before
		if a := Decide(in); a != CrowdAbandon {
			t.Errorf("max %d life 60: %v, want crowd-abandon", max, a)
		}
		in.Life, in.HealReady, in.RejuvReady = max*50/100, false, false
		if a := Decide(in); a != CrowdAbandon {
			t.Errorf("max %d no ready potion: %v, want crowd-abandon", max, a)
		}
	}
}
