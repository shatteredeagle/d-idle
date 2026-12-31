package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// A later corpse try starts healthy (card corpseretry3): a hurt hero in town gets a heal-only visit first, a healthy one
// costs no extra step. Two builds, since the rule reads no class data.
func TestHealBeforeRetry(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, hurt := range []bool{true, false} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Bot.CorpseRetries = 3 })
			g.w.set(func(w *world) {
				w.class, w.area, w.maxL = class, 1, 40
				w.life = 40
				if hurt {
					w.life = 4
				}
			})
			ok := g.r.healBeforeRetry(context.Background(), control{}, 2, 3)
			want := 0
			if hurt {
				want = 1
			}
			if !ok || g.w.count("chores heal before the next corpse try") != want {
				t.Fatalf("class %v hurt %v: ok %v log %s", class, hurt, ok, g.w.log())
			}
		}
	}
}

// When the heal does not lift life above the resume line the remaining tries are skipped.
func TestHealBeforeRetrySkipsWhenStillHurt(t *testing.T) {
	g := newRig(t)
	g.town.choresErr = context.DeadlineExceeded
	g.w.set(func(w *world) { w.area, w.maxL, w.life = 1, 40, 4 })
	if g.r.healBeforeRetry(context.Background(), control{}, 2, 3) {
		t.Fatalf("a try was allowed at 4/40: %s", g.w.log())
	}
}
