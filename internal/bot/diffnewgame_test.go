package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
)

// Card diffnewgame: an attached backend cannot start a fresh game, so ensureDifficulty never calls NewGame and never bans.
func TestDiffNewGameSkippedWhenBackendCannotRestart(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, can := range []bool{false, true} {
			t.Run(class.String(), func(t *testing.T) {
				g := campaignRig(t, &fakeQuests{}, 30)
				var cy Cycler = fakeCycler{g.w}
				if !can {
					cy = noRestartCycler{fakeCycler{g.w}}
				}
				g.r.d.Cycler = cy
				c := control{goal: &goals.Goal{}, spec: goalSpec{kind: goals.Campaign, difficulty: "nightmare"}}
				g.w.set(func(w *world) { w.class, w.area = class, 1 })
				snap, _ := g.w.snapshot()
				g.r.ensureDifficulty(context.Background(), snap, c)
				want := 0
				if can {
					want = 1
				}
				if n := g.w.count("newgame nightmare"); n != want {
					t.Fatalf("can=%v: %d NewGame calls, want %d (%v)", can, n, want, g.w.log())
				}
				if !can {
					if !g.r.loop.diffBan["nightmare"].IsZero() || g.r.loop.diffTries != 0 {
						t.Fatalf("a backend that cannot restart must not count as a failed try")
					}
					// within the interval: no second attempt
					g.r.ensureDifficulty(context.Background(), snap, c)
					g.e.Clock.Sleep(11 * time.Minute)
					g.r.ensureDifficulty(context.Background(), snap, c)
					if n := g.w.count("newgame nightmare"); n != 0 {
						t.Fatalf("NewGame called after the interval: %v", g.w.log())
					}
				}
			})
		}
	}
}
