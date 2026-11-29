package town

import (
	"testing"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2"
)

// Two heroes of different level and merc state feed the band different cost inputs (no class named: the level and the
// merc are what differ, the price tables decide the rest).
func TestMercReviveInputs(t *testing.T) {
	dead := d2.Merc{Present: true, Alive: false, Level: 14}
	if got := deadMercRevive(dead, 20); got != 1470 { // (14*14/2)*15
		t.Fatalf("dead merc level 14: %d", got)
	}
	if got := deadMercRevive(d2.Merc{Present: true, Alive: true, Level: 14}, 20); got != 0 {
		t.Fatalf("a live merc has no upcoming revive: %d", got)
	}
	if got := deadMercRevive(d2.Merc{}, 20); got != 0 {
		t.Fatalf("no merc: %d", got)
	}
	// unread level: the level a hire offers at clvl 14 (9) prices the 600 of docs/sellskip.md 3
	if got := deadMercRevive(d2.Merc{Present: true}, 14); got != 600 {
		t.Fatalf("unread level at clvl 14: %d", got)
	}
	// the cycle always carries one revive, alive or not, and grows with the hero
	lo, hi := mercReviveAt(d2.Merc{}, 14), mercReviveAt(d2.Merc{}, 60)
	if lo <= 0 || hi <= lo {
		t.Fatalf("cycle revive %d then %d", lo, hi)
	}
}

func TestNilSnapshotCosts(t *testing.T) {
	var tw Town
	if tw.UpcomingCosts(nil) != (appetite.Costs{}) || tw.CycleCosts(nil) != (appetite.Costs{}) || tw.AppetiteWealth(nil) != 0 {
		t.Fatal("nil snapshot must read zero")
	}
}
