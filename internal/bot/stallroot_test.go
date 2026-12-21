package bot

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// broke75279Loot sells every pack item (the looter's verdict).
type broke75279Loot struct{ fakeLoot }

func (broke75279Loot) Evaluate(d2.Item) Verdict { return VerdictSell }

// Card stallroot (SXA3009, SXG3011, SXB3011): a broke hero in town, refused for "no town portal", must earn gold inside 60
// virtual seconds with a logged action: sell what it carries (below bot.sellMinItems too), else keep the planner off the
// refused target. A hero that can pay a scroll is left to the chores trip. Two classes.
func TestBrokeNoPortalRefusalEarns(t *testing.T) {
	const refusal = "area not allowed now: Underground Passage Level 1 (10): route guard (no town portal for the underground_passage road)"
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name      string
			gold      int
			sellItems int
			want      string // log line expected within 60 virtual seconds ("" = none)
			skipped   bool
		}{
			{"sells 3 items", 19, 3, "sold for gold", false},
			{"nothing to sell: off the target", 19, 0, "nothing to sell", true},
			{"can pay a scroll: left alone", 500, 3, "", false},
		} {
			buf := &lockedBuf{}
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
				tu.Route.EarlyRoute = 1
				d.Loot = broke75279Loot{fakeLoot{}}
			})
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.maxL, w.life = class, 21, 1, 900, 900
				w.gold0 = tc.gold
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 1 && u.Class != 5 { // no portal scroll
						keep = append(keep, u)
					}
				}
				for i := 0; i < tc.sellItems; i++ {
					keep = append(keep, d2.Unit{ID: uint32(800 + i), Type: d2.TypeItem, Class: 40 + i, Item: &d2.Item{Where: d2.ContInventory}})
				}
				w.items = keep
			})
			g.r.Start(reach(30))
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			g.r.poll()
			g.r.ob.targetArea = 16 // Pit Level 2, the refused target of the stalls
			ctx := context.Background()
			start := g.clock.Now()
			for g.clock.Now().Sub(start) < 60*time.Second {
				g.r.do(ctx, g.r.control(), StateTraveling, "walk", 0, "walk", func(context.Context) error {
					return g.r.refuse(fmt.Errorf("%w: %s", errAreaGated, strings.TrimPrefix(refusal, "area not allowed now: ")))
				})
				g.r.poll()
			}
			out := buf.String()
			if got := strings.Contains(out, "stallroot:") && strings.Contains(out, tc.want); tc.want != "" && !got {
				t.Errorf("%v %s: no action line inside 60 s:\n%s", class, tc.name, out)
			}
			if tc.want == "" && strings.Contains(out, "stallroot:") {
				t.Errorf("%v %s: acted though the hero can pay:\n%s", class, tc.name, out)
			}
			// the gate's own skip is 150 s; the stallroot skip is brokeNoPortalLong
			g.r.obMu.Lock()
			long := g.r.avoid[16].Sub(start) > 5*time.Minute
			g.r.obMu.Unlock()
			if tc.skipped != long {
				t.Errorf("%v %s: long skip of the refused target = %v, want %v", class, tc.name, long, tc.skipped)
			}
			// the fake chore tops the belt up, which is a change of facts and so a second look; the fake sells nothing
			if n := g.w.count("chores broke, refused"); (tc.sellItems > 0 && tc.want != "") != (n > 0) || n > 2 {
				t.Errorf("%v %s: sell chores %d (log %s)", class, tc.name, n, g.w.log())
			}
		}
	}
}
