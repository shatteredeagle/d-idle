package combat

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Card navstall (docs/probes/nav-stall-2026-12-05.md): a melee hero swung at a monster it could not hurt for 120 virtual
// seconds because the blocked-swing count lived in one Clear call and the pack fight is called again every 2 to 3 s.
// The count now survives the calls: a unit that ten swings per round never scratched is requeued, then ignored.
func TestBlockedSwingsCountAcrossShortClearCalls(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Barbarian} {
		h, g := newHandGame(t)
		g.p.Class = class
		g.p.Level = 1
		g.p.Skills = []d2.Skill{{ID: 0, Level: 1}}
		g.p.LeftSkill, g.p.RightSkill = 0, 0
		g.aura = 0
		h.s.addMon(10, clsFallen, 104, 100, 30, 0, 5)
		h.s.meleeDmg = 0 // the swing lands on nothing: the monster is behind a wall
		d := &d2dClick{handGame: g}
		h.f.e.In = d
		calls := 0
		for ; calls < 40; calls++ {
			res, err := h.f.Clear(context.Background(), ClearOpts{Timeout: 3 * time.Second})
			if err != nil {
				t.Fatalf("%v: %v", class, err)
			}
			if len(res.Ignored) > 0 {
				break
			}
		}
		if calls >= 40 {
			t.Fatalf("%v: 40 short calls and the unit is still fought (%d swings)", class, len(d.swings))
		}
		if n := h.f.commit.requeues[10]; n != maxRequeues {
			t.Errorf("%v: requeues %d, want %d before the ignore", class, n, maxRequeues)
		}
	}
	_ = input.Left
}
