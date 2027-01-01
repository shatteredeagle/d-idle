package combat

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
)

// Card sorcstandoff: in a staged boss fight the fighter ends Kill at once when the boss runner's retreat line is crossed (the line
// sees the adds, not the boss); unstaged, with no line, or with knob boss.behaviour off it fights on. Sorceress and Paladin.
func TestStagedYieldEndsTheKillOnTheLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			name      string
			staged    bool
			line      bool
			behaviour int
			want      bool
		}{
			{"staged line", true, true, 1, true},
			{"unstaged", false, true, 1, false},
			{"no line", true, false, 1, false},
			{"behaviour off", true, true, 0, false},
		} {
			h := newHarness(t)
			h.s.class = class
			h.s.castDmg = 30
			h.s.mana, h.s.maxM = 200, 200
			h.s.life = 60
			h.f.e.Tune.Boss.Behaviour = c.behaviour
			h.f.e.Tune.Combat.CrowdN = 0 // the crowd rules of the ladder are off here: this test reads the boss retreat line alone
			h.s.addMon(10, clsBoss, 125, 100, 3000, 0, 0)
			for i := 0; i < 6; i++ {
				h.s.addMon(uint32(20+i), clsFallen, 104+float64(i%3), 97+float64(i%2)*6, 3000, 0, 0)
			}
			var asked, sawBoss int
			if c.line {
				h.f.SetStagedYield(func(lifePct int, crowd func(int) int) bool {
					asked++
					if n := crowd(40); n > sawBoss {
						sawBoss = n
					}
					return lifePct < 65 && crowd(12) >= 5
				})
			}
			if c.staged {
				h.f.SetStaged(10)
			}
			h.f.e.Tune.Combat.ClearMaxSec = 3 // a fight that does not yield ends on its own time limit
			err := h.f.Kill(context.Background(), 10)
			if got := errors.Is(err, ErrStagedYield); got != c.want {
				t.Errorf("%v %s: yield %v (err %v), want %v", class, c.name, got, err, c.want)
			}
			if c.want && sawBoss != 6 {
				t.Errorf("%v %s: the crowd counted %d within 40, want the 6 adds without the boss", class, c.name, sawBoss)
			}
		}
	}
}
