package town_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// manatrip3: a recovery visit (potion floor) whose mana floor is already met wants no mana, so it logs no "mana trip"
// line; with no mana potion left the same visit is a mana trip. Two casters (class data, not the Sorceress alone).
func TestRecoveryVisitWithManaFloorMetIsNoManaTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Necromancer} {
		for _, have := range []int{0, 1} {
			r := audit(t, 500, 15, false)
			r.W.Player.Class = class
			r.Env.Tune.Resource.RecoveryManaFloor = 1
			r.Env.Tune.Resource.KitPotionGold, r.Env.Tune.Resource.KitTPGold = 30, 100
			r.W.Add("tsc", d2.ContInventory, 9, 3)
			for i := 0; i < have; i++ {
				r.W.Add("mp1", d2.ContBelt, 2+i, 0)
			}
			var buf bytes.Buffer
			r.Env.Log = slog.New(slog.NewTextHandler(&buf, nil))
			if _, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, PotionFloor: 2}); err != nil {
				t.Fatal(err)
			}
			got := strings.Contains(buf.String(), "mana trip: bought")
			if want := have == 0; got != want {
				t.Errorf("%v with %d mana potions: mana trip line %v, want %v\n%s", class, have, got, want, buf.String())
			}
		}
	}
}
