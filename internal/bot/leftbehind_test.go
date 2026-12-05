package bot

import (
	"strings"
	"sync/atomic"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

type leftLoot struct {
	fakeLoot
	n *atomic.Int64
}

func (l leftLoot) LeftBehind() int  { return int(l.n.Load()) }
func (l leftLoot) ClearLeftBehind() { l.n.Store(0) }

// Valuables left on the ground for lack of room raise a trip when the pack is 80 percent full, even below the
// ordinary inventory trip line (InvFullPct), and not when the pack has room. Card stalls (2026-12-05) made the line a
// fallback: below it the trip also comes when the pack holds something sellable (TestLeftBehindNeedDrivenTrip); this
// test pins the case with nothing to sell (every item is a keeper), where 75 percent still raises no trip.
func TestLeftBehindValuablesRaiseATripFromEightyPercent(t *testing.T) {
	var n atomic.Int64
	g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { d.Loot = leftLoot{fakeLoot{}, &n} })
	fill := func(plates int) {
		g.w.set(func(w *world) {
			w.area, w.gold0 = 8, 0
			w.items = nil
			for i := 0; i < plates; i++ { // Plate Mail is 2x3 in the fake catalog
				w.items = append(w.items, d2.Unit{ID: uint32(800 + i), Type: d2.TypeItem, Class: 3, Item: &d2.Item{Where: d2.ContInventory}})
			}
		})
	}
	fill(5) // 30 of 40 cells = 75 percent: below the line
	n.Store(2)
	s, _ := g.w.snapshot()
	if plan, _, ok := g.r.choresDue(s); ok && strings.Contains(plan.Reason, "left on the ground") {
		t.Fatalf("75%% full must not raise it: %+v", plan)
	}
	fill(6) // 36 cells = 90 percent
	s, _ = g.w.snapshot()
	plan, _, ok := g.r.choresDue(s)
	if !ok || !plan.Sell || !plan.Stash || !strings.Contains(plan.Reason, "left on the ground") {
		t.Fatalf("90%% full with left-behind valuables: ok=%v plan=%+v", ok, plan)
	}
	n.Store(0)
	g.w.set(func(w *world) { w.items = w.items[:0] })
	fill(5)
	s, _ = g.w.snapshot()
	if plan, _, ok := g.r.choresDue(s); ok && strings.Contains(plan.Reason, "left on the ground") {
		t.Fatalf("nothing left behind must not raise it: %+v", plan)
	}
}

type sellLoot struct{ leftLoot }

func (sellLoot) Evaluate(d2.Item) Verdict { return VerdictSell }

// The Neo case (log 2026-12-05 10:14 to 10:21: pack 70 to 77 percent, five items left, no trip): below the 80 percent
// line a trip is raised when something in the pack can be sold, not sooner than town.makeRoomMin after the last trip,
// and not when the pack holds only keepers. Both classes; the old rule (80 percent only) fails the first check.
func TestLeftBehindNeedDrivenTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, sellable := range []bool{true, false} {
			var n atomic.Int64
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) {
				if sellable {
					d.Loot = sellLoot{leftLoot{fakeLoot{}, &n}}
				} else {
					d.Loot = leftLoot{fakeLoot{}, &n}
				}
			})
			g.w.set(func(w *world) {
				w.area, w.gold0, w.class = 8, 0, class
				w.items = nil
				for i := 0; i < 5; i++ { // 30 of 40 cells = 75 percent
					w.items = append(w.items, d2.Unit{ID: uint32(800 + i), Type: d2.TypeItem, Class: 3, Item: &d2.Item{Where: d2.ContInventory}})
				}
			})
			n.Store(3)
			s, _ := g.w.snapshot()
			plan, _, ok := g.r.choresDue(s)
			got := ok && strings.Contains(plan.Reason, "left on the ground")
			if got != sellable {
				t.Fatalf("%v sellable=%v: trip=%v plan=%+v", class, sellable, got, plan)
			}
			if sellable { // the interval: a trip just now blocks the next one
				g.r.setLastTrip(g.r.e.Clock.Now())
				if plan, _, ok := g.r.choresDue(s); ok && strings.Contains(plan.Reason, "left on the ground") {
					t.Fatalf("%v: a second trip inside makeRoomMin: %+v", class, plan)
				}
			}
		}
	}
}
