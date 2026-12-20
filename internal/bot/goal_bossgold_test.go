package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// Card bossgoldgate: an emergency potion trip (empty belt) must not cancel a running boss script when the purse cannot buy
// a potion, or when the boss is a few hits from dead and the hero is not in potion-emergency life. Two builds: the default
// Sorceress and a Paladin.
func TestBossRunEmergencyTripGates(t *testing.T) {
	const uniqueFlag = 1 << 3 // boss bit, no champion bit
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name     string
			gold     int
			stash    int
			life     int
			bossLife int // 0 = no boss in range
			bossRun  bool
			wantTrip bool
		}{
			{"enough gold, healthy boss: trip", 300, 0, 100, 60, true, true},
			{"enough gold, boss under 10, hero healthy: held", 300, 0, 80, 5, true, false},
			{"enough gold, boss under 10, hero under 30: trip", 300, 0, 20, 5, true, true},
			{"enough gold, boss at the line: trip", 300, 0, 80, 10, true, true},
			{"enough gold, no boss in range: trip", 300, 0, 80, 0, true, true},
			{"no boss run, boss almost dead: trip as before", 300, 0, 80, 5, false, true},
		} {
			g, _ := kitField(t, 12, 0, true, tc.gold)
			g.w.set(func(w *world) {
				w.class, w.stash0, w.life, w.maxL = class, tc.stash, tc.life, 100
				if tc.bossLife > 0 {
					w.mons = append(w.mons, d2.Unit{ID: 7000, Type: d2.TypeMonster, Class: 156, X: w.x + 5, Y: w.y, Mode: d2.MonModeStand,
						Monster: &d2.MonsterInfo{Flags: uniqueFlag, LifePct: tc.bossLife}})
				}
			})
			g.r.bossRun.Store(tc.bossRun)
			g.r.setLastTrip(g.e.Clock.Now().Add(-time.Hour))
			s, _ := g.w.snapshot()
			if _, emerg, ok := g.r.choresDue(s); !ok || !emerg {
				t.Fatalf("class %v %s: setup is not an emergency trip (ok %v emergency %v)", class, tc.name, ok, emerg)
			}
			if got := g.r.tripDue(s); got != tc.wantTrip {
				t.Errorf("class %v %s: tripDue %v, want %v", class, tc.name, got, tc.wantTrip)
			}
		}
	}
}

// Rule 1 alone: the plan buys potions and gold plus stash is below resource.kitPotionGold, so the trip buys nothing.
func TestBossTripHeldPurse(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			gold, stash int
			potions     bool
			want        bool
		}{
			{20, 0, true, true},
			{20, 5, true, true},
			{20, 500, true, false}, // the stash pays for the potion
			{29, 1, true, false},
			{20, 0, false, false}, // not a potion trip: rule 1 does not apply
		} {
			g, _ := kitField(t, 12, 0, true, tc.gold)
			g.w.set(func(w *world) { w.class, w.stash0 = class, tc.stash })
			s, _ := g.w.snapshot()
			if got := g.r.bossTripHeld(s, ChorePlan{Potions: tc.potions}); got != tc.want {
				t.Errorf("class %v gold %d stash %d potions %v: held %v, want %v", class, tc.gold, tc.stash, tc.potions, got, tc.want)
			}
		}
	}
}

// Card bosstriplog: each held emergency trip logs one "boss trip held" line, at most one per 10 s of the injected clock,
// none when the trip is not held, and the throttle resets when the boss run ends.
func TestBossTripHeldLog(t *testing.T) {
	const uniqueFlag = 1 << 3
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name           string
			gold, life     int
			bossLife       int
			want           string
			wantKV         []string
			wantLinesFirst int
		}{
			{"purse", 5, 80, 60, "purse", []string{"bossLifePct=60", "heroLifePct=80", "gold=5", "potions=true"}, 1},
			{"finish-kill", 300, 80, 5, "finish-kill", []string{"bossLifePct=5", "heroLifePct=80", "gold=300"}, 1},
			{"no hold", 300, 80, 60, "", nil, 0},
		} {
			g, _ := kitField(t, 12, 0, true, tc.gold)
			buf := &bytes.Buffer{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			g.w.set(func(w *world) {
				w.class, w.life, w.maxL = class, tc.life, 100
				w.mons = append(w.mons, d2.Unit{ID: 7000, Type: d2.TypeMonster, Class: 156, X: w.x + 5, Y: w.y, Mode: d2.MonModeStand,
					Monster: &d2.MonsterInfo{Flags: uniqueFlag, LifePct: tc.bossLife}})
			})
			g.r.bossRun.Store(true)
			g.r.setLastTrip(g.clock.Now().Add(-time.Hour))
			s, _ := g.w.snapshot()
			lines := func() int { return strings.Count(buf.String(), "boss trip held") }
			// the purse rule is out of reach of tripDue (choresDue refuses a trip with no gold first): call the hold directly
			tick := func() {
				if tc.name == "purse" {
					if rule := g.r.bossTripRule(s, ChorePlan{Potions: true}); rule != "" {
						g.r.logBossTripHeld(s, ChorePlan{Potions: true}, rule)
					}
					return
				}
				g.r.tripDue(s)
			}
			tick()
			if got := lines(); got != tc.wantLinesFirst {
				t.Fatalf("class %v %s: %d lines, want %d: %s", class, tc.name, got, tc.wantLinesFirst, buf)
			}
			if tc.want == "" {
				continue
			}
			for _, kv := range append(tc.wantKV, "rule="+tc.want) {
				if !strings.Contains(buf.String(), kv) {
					t.Errorf("class %v %s: line lacks %q: %s", class, tc.name, kv, buf)
				}
			}
			g.clock.Sleep(9 * time.Second)
			tick()
			if got := lines(); got != 1 {
				t.Errorf("class %v %s: %d lines inside the 10 s gap, want 1", class, tc.name, got)
			}
			g.clock.Sleep(2 * time.Second)
			tick()
			if got := lines(); got != 2 {
				t.Errorf("class %v %s: %d lines after the gap, want 2", class, tc.name, got)
			}
			g.r.bossRun.Store(false)
			g.r.tripDue(s)
			g.r.bossRun.Store(true)
			tick()
			if got := lines(); got != 3 {
				t.Errorf("class %v %s: %d lines after a new boss run, want 3", class, tc.name, got)
			}
		}
	}
}
