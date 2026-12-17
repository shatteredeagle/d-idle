package loot_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/loot"
)

// SoloLeveling sell-junk economy (PickitOverrides.js:103-117, Sorceress.SoloLeveling.js:72)
// is the default: below 25000 gold pick anything worth 10 gold per cell.
func TestSLJunkEconomyDefaults(t *testing.T) {
	d := env.DefaultLootTuning()
	if d.LowGoldBelow != 25000 || d.MinValuePerCell != 10 {
		t.Fatalf("lowGoldBelow %d minValuePerCell %d, want 25000 and 10", d.LowGoldBelow, d.MinValuePerCell)
	}
	if d.PoorGoldBelow != 300 || d.PoorMinSell != 20 {
		t.Fatalf("poor-mode line moved: %d %d", d.PoorGoldBelow, d.PoorMinSell)
	}
}

func TestSLJunkEconomyTakesJunkWhileBelow25k(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			gold int
			take bool
		}{{5000, true}, {24999, true}, {26000, false}} {
			l, r := newLooter(t)
			w := r.W
			dress(w)
			w.Player.Class = class
			w.Player.Gold = c.gold
			w.AddGround("dgr", 4, 6021, 4931) // magic: a normal dagger is a pickit drop row
			rep, _ := l.PickUp(context.Background(), loot.PickOpts{})
			if got := len(rep.Picked) == 1; got != c.take {
				t.Errorf("class %v gold %d: picked %v, want %v (%+v)", class, c.gold, got, c.take, rep.Skipped)
			}
		}
	}
}
