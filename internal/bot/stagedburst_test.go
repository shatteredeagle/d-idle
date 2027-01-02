package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

type stagedFighter struct {
	Fighter
	on bool
}

func (s stagedFighter) Staged() bool { return s.on }

// Card stagedfix (review D5-4, D4-3): the potion burst rule no longer knows about staged boss runs, so the sixth drink in the window
// becomes a scroll portal there too (owner decision 2027-01-03, review question 6). Two classes, boss.behaviour 1 and 0.
func TestStagedPotionBurstBecomesPortal(t *testing.T) {
	for _, c := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, behaviour := range []int{1, 0} {
			g, s := earlyRig(t, c, 6)
			g.r.d.Fighter = stagedFighter{g.r.d.Fighter, true}
			g.r.e.Tune.Boss.Behaviour = behaviour
			last := SafetyDrinkLife
			for i := 0; i < 6; i++ {
				last = g.r.earlyExit(s, SafetyDrinkLife)
				g.clock.Sleep(time.Second)
			}
			if last != SafetyTownPortal {
				t.Errorf("%v behaviour %d: 6th drink %v, want the town portal", c, behaviour, last)
			}
		}
	}
}
