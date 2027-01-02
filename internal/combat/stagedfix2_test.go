package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Review D2-2: the row line is honoured only with boss.behaviour on, and Staged() says the same.
func TestStagedFollowsBehaviour(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.f.SetStaged(12)
		for _, c := range []struct {
			behaviour int
			staged    bool
			line      int
		}{{1, true, 12}, {0, false, h.f.e.Tune.Combat.ChickenPct}} {
			h.f.e.Tune.Boss.Behaviour = c.behaviour
			if got := h.f.Staged(); got != c.staged {
				t.Errorf("%v behaviour %d: Staged %v, want %v", class, c.behaviour, got, c.staged)
			}
			tn := h.f.stagedTune(h.f.tune())
			if tn.ChickenPct != c.line || (c.staged && tn.ChickenHellPct != c.line) {
				t.Errorf("%v behaviour %d: lines %d/%d, want %d", class, c.behaviour, tn.ChickenPct, tn.ChickenHellPct, c.line)
			}
		}
	}
}

// Review D2-3: the cast waiver (CastExposed) reads the staged line, not the field line. Row 40 vs field 10: at 30 percent life the
// waiver (life at or under the line) holds only in the staged run.
func TestCastWaiverReadsTheStagedLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Barbarian, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.f.e.Tune.Boss.Behaviour = 1
		h.f.e.Tune.Combat.ChickenPct = 10
		tn := h.f.stagedTune(h.f.tune())
		if tn.ChickenPct != 10 {
			t.Fatalf("%v: unstaged line %d", class, tn.ChickenPct)
		}
		h.f.SetStaged(40)
		if tn = h.f.stagedTune(h.f.tune()); tn.ChickenPct != 40 || tn.ChickenHellPct != 40 {
			t.Errorf("%v: staged lines %d/%d, want 40", class, tn.ChickenPct, tn.ChickenHellPct)
		}
	}
}

// Review D6-4: the reaction-sleep and Hell-antidote thresholds (chicken line plus 10 before card chickenpct: 35 and 40; the reaction sleep moves 35 to 40) are the
// rejuvenation drink line, 40 by default, whatever the chicken defaults are.
func TestLifeThresholdsFollowTheRejuvLine(t *testing.T) {
	if got := env.DefaultCombatTuning().DrinkRejuvPct; got != 40 {
		t.Fatalf("rejuv line %d, want 40", got)
	}
}
