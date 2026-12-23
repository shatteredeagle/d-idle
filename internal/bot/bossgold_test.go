package bot

import (
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// Card bossgold: a boss restart after an unfinished run holds (needs_gold_farm) when the belt has no healing and the purse
// cannot buy one potion and one portal scroll. Three builds: Sorceress, Paladin, Necromancer.
func TestBossRestartHold(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin, d2.Necromancer} {
		for _, tc := range []struct {
			name        string
			gold, stash int
			hp          int
			restart     bool
			otherBoss   bool
			wantHold    bool
		}{
			{"restart, empty belt, 25 gold", 25, 0, 0, true, false, true},
			{"restart, empty belt, one potion short of both", 129, 0, 0, true, false, true},
			{"restart, empty belt, purse buys potion and scroll", 130, 0, 0, true, false, false},
			{"restart, empty belt, stash makes it", 20, 110, 0, true, false, false},
			{"restart, belt has healing, no gold", 0, 0, 2, true, false, false},
			{"first start is never held", 0, 0, 0, false, false, false},
			{"other boss has no unfinished run", 0, 0, 0, false, true, false},
		} {
			g, _ := kitField(t, 12, tc.hp, true, tc.gold)
			g.w.set(func(w *world) { w.class, w.stash0 = class, tc.stash })
			if tc.restart {
				g.r.bossStart = map[string]time.Time{"Andariel": g.e.Clock.Now()}
			} else if tc.otherBoss {
				g.r.bossStart = map[string]time.Time{"Mephisto": g.e.Clock.Now()}
			}
			s, _ := g.w.snapshot()
			hold := g.r.bossRestartHold("Andariel", s)
			if (hold != nil) != tc.wantHold {
				t.Errorf("class %v %s: hold %v, want %v", class, tc.name, hold, tc.wantHold)
			}
			if hold != nil && hold.Need != "needs_gold_farm" {
				t.Errorf("class %v %s: need %q", class, tc.name, hold.Need)
			}
		}
	}
}

// KillBoss returns the hold before the boss script starts, and the script is not called.
func TestKillBossRestartHeld(t *testing.T) {
	g, _ := kitField(t, 12, 0, true, 10)
	called := false
	g.r.d.Task = &TaskDeps{Boss: func(context.Context, string) error { called = true; return nil }}
	g.r.bossStart = map[string]time.Time{"Andariel": g.e.Clock.Now()}
	g.r.poll()
	err := taskActs{r: g.r}.KillBoss(context.Background(), "Andariel")
	var ref *Refused
	if !errors.As(err, &ref) || ref.Need != "needs_gold_farm" || called {
		t.Fatalf("err %v called %v, want a needs_gold_farm hold and no boss run", err, called)
	}
}

// Card bosskitbudget: while the Andariel kit is shopped the visit keeps the price of one boss kit back from optional buys, and
// once a full tome of scrolls was bought since the last boss kill the reserve is the whole purse. Two builds. mercReserve
// carries it into ChorePlan.ReserveGold (goal.go advanceTrip needs no change).
func TestBossKitReserve(t *testing.T) {
	for _, class := range []d2.Class{d2.Amazon, d2.Necromancer} {
		for _, tc := range []struct {
			name   string
			level  int
			bought int32
			want   func(rt int) int // from kit prices
		}{
			{"kit on, no scrolls bought", 17, 0, nil},
			{"kit on, tome target bought", 17, 7, func(int) int { return 1000 + 1 }},
			{"kit off at clvl 3", 3, 0, func(int) int { return 0 }},
		} {
			g := newRig(t)
			g.r.e.Tune.Town.Plan = 2
			g.r.d.Town = healingByProfile{Townsman: g.r.d.Town, healing: map[string]int{"andariel": 5}}
			g.w.set(func(w *world) { w.class, w.level, w.gold0 = class, tc.level, 1000 })
			g.r.poll()
			g.r.tpBossBought.Store(tc.bought)
			s := g.r.latest()
			got := g.r.mercReserve(s)
			rt := g.r.e.Tune.Resource
			want := 5 * rt.KitPotionGold // the planner here answers healing only
			if tc.want != nil {
				want = tc.want(0)
			}
			if got != want {
				t.Errorf("class %v %s: reserve %d, want %d", class, tc.name, got, want)
			}
		}
	}
}

// The minute line's tpDiag adds each bought scroll to the per-boss count the reserve reads.
func TestTPBossBoughtCounts(t *testing.T) {
	g := newRig(t)
	g.r.d.Town = &tpDiagTown{fakeTown: g.r.d.Town.(*fakeTown), n: 1, bought: 3}
	g.w.set(func(w *world) { w.state = d2.StateInGame })
	g.r.poll()
	s := g.r.latest()
	g.r.obMu.Lock()
	g.r.tpDiag(s)
	g.r.obMu.Unlock()
	if n := g.r.tpBossBought.Load(); n != 3 {
		t.Fatalf("count %d, want 3", n)
	}
}
