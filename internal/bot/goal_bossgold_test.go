package bot

import (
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
