package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

func bufSnap(c d2.Class, clvl, maxMana int) *d2.Snapshot {
	return &d2.Snapshot{State: d2.StateInGame, Player: &d2.Player{Class: c, Level: clvl, MaxMana: maxMana, Difficulty: d2.Normal}}
}

// The pack buffer comes from the class table and scales with max mana and the knob; 0 percent turns it off. Sorceress
// (mana) and Paladin (healing); an unknown class gets none and is logged once, never another class's row.
func TestPackBufferFromData(t *testing.T) {
	rg := newRig(t)
	for _, tc := range []struct {
		name   string
		s      *d2.Snapshot
		pct    int
		hp, mp int
	}{
		{"sorceress carries spare mana only (card manasupply)", bufSnap(d2.Sorceress, 16, 35), 100, 0, 4},
		{"sorceress below clvl 6 carries none", bufSnap(d2.Sorceress, 4, 35), 100, 0, 0},
		{"barbarian clvl 20", bufSnap(d2.Barbarian, 20, 0), 100, 5, 0},
		{"paladin at half size", bufSnap(d2.Paladin, 20, 60), 50, 2, 0},
		{"paladin, knob off", bufSnap(d2.Paladin, 20, 60), 0, 0, 0},
		{"paladin clvl 10", bufSnap(d2.Paladin, 10, 40), 100, 2, 0},
		{"paladin clvl 4", bufSnap(d2.Paladin, 4, 20), 100, 0, 0},
		{"unknown class", bufSnap(d2.Class(9), 16, 65), 100, 0, 0},
		{"no snapshot", nil, 100, 0, 0},
	} {
		rg.r.e.Tune.Resource.PackBufferPct = tc.pct
		if hp, mp := rg.r.packBuffer(tc.s); hp != tc.hp || mp != tc.mp {
			t.Errorf("%s: hp %d mp %d, want %d and %d", tc.name, hp, mp, tc.hp, tc.mp)
		}
	}
}

// A visit built by fullChores carries the buffer; a plan that buys no potions is left alone (withRouteKit).
func TestFullChoresCarryThePackBuffer(t *testing.T) {
	for _, tc := range []struct {
		class  d2.Class
		hp, mp int
	}{{d2.Barbarian, 5, 0}, {d2.Paladin, 4, 0}} {
		rg := newRig(t)
		s := bufSnap(tc.class, 16, 35)
		s.Player.Life, s.Player.MaxLife = 100, 100
		rg.r.obMu.Lock()
		rg.r.ob.lastSnap = s
		rg.r.obMu.Unlock()
		if p := rg.r.fullChores("loop"); p.BufHealing != tc.hp || p.BufMana != tc.mp {
			t.Errorf("%v: fullChores buffer %d/%d, want %d/%d", tc.class, p.BufHealing, p.BufMana, tc.hp, tc.mp)
		}
		if p := rg.r.withRouteKit(ChorePlan{Heal: true}); p.BufHealing+p.BufMana != 0 {
			t.Errorf("%v: a heal trip got a buffer: %+v", tc.class, p)
		}
		if p := rg.r.withRouteKit(ChorePlan{Potions: true}); p.BufHealing != tc.hp || p.BufMana != tc.mp {
			t.Errorf("%v: a potion trip got %d/%d, want %d/%d", tc.class, p.BufHealing, p.BufMana, tc.hp, tc.mp)
		}
	}
}

// The low-water mark is set only from the kit gate level, with the gold for a refill above the floor, and only for mana
// when the class uses it; the trip verdict then fires before the road guard (at 0 potions) would.
func TestLowWaterBeforeTheGuard(t *testing.T) {
	for _, tc := range []struct {
		name           string
		class          d2.Class
		gold, clvl     int
		haveHP, haveMP int
		wantTrip       bool
	}{
		{"sorceress, no mana anywhere: buffer trip", d2.Sorceress, 900, 16, 6, 0, true},
		{"sorceress, spares in hand", d2.Sorceress, 900, 16, 6, 8, false},
		{"paladin, healing down to 2 of 6, below the kit gate level", d2.Paladin, 900, 5, 2, 0, false},
		{"paladin, no gold above the floor", d2.Paladin, 200, 16, 2, 0, false},
		{"paladin, healing down to 4 of 6", d2.Paladin, 900, 16, 4, 0, true},
		{"barbarian, healing down", d2.Barbarian, 900, 16, 5, 0, true},
		{"paladin, healing 8", d2.Paladin, 900, 16, 8, 0, false},
		{"paladin never trips for mana", d2.Paladin, 900, 16, 8, 0, false},
	} {
		rg := newRig(t)
		in := resource.Input{Class: tc.class, Level: tc.clvl, Gold: tc.gold, HasTP: true, LastTripGold: -1, Belt: resource.Belt{HP: 4, MP: 1}, Life: 100, MaxLife: 100, Mana: 30, MaxMana: 35}
		rg.r.fillLowWater(&in, bufSnap(tc.class, tc.clvl, 35), tc.haveHP, tc.haveMP)
		trip := resource.TownTripTrigger(in, resource.FromEnv(*rg.r.e.Tune))
		if trip.Go != tc.wantTrip {
			t.Errorf("%s: trip %v (%s), want %v", tc.name, trip.Go, trip.Reason, tc.wantTrip)
		}
	}
}
