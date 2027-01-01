package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// L1 (progression levers 2026-12-11): a visit with low mana runs the free Akara heal before the shop, and the shop
// then buys only the field floor of mana potions; when the heal does not refill mana the purchase is unchanged.
func TestHealFirstShrinksManaTopUp(t *testing.T) {
	for _, c := range []struct {
		name  string
		class d2.Class
		level int
		heals bool
		want  int
	}{
		{"sorceress healed below kit level, empty belt", d2.Sorceress, 5, true, 4}, // manatrip2: was 2, the trip came for mana
		{"sorceress healed at kit level", d2.Sorceress, 12, true, 4},
		{"barbarian healed", d2.Barbarian, 12, true, 2},
		{"paladin healed", d2.Paladin, 12, true, 2},
		{"sorceress not refilled", d2.Sorceress, 12, false, 4},
		{"sorceress level 5 not refilled", d2.Sorceress, 5, false, 4},
		{"barbarian not refilled", d2.Barbarian, 12, false, 4},
	} {
		r := audit(t, 1500, c.level, false)
		r.W.Player.Class = c.class
		r.W.Player.Mana = 1
		r.Env.Tune.Resource.KitPotionGold, r.Env.Tune.Resource.KitTPGold = 30, 100
		r.Env.Tune.Resource.BeltPlan = 3
		r.W.Add("tsc", d2.ContInventory, 9, 3)
		if !c.heals {
			r.W.Heal[r.Akara.Class] = false
		}
		rep, _ := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Heal: true})
		if got := boughtLike(rep, "Mana"); got != c.want {
			t.Errorf("%s: bought %d mana potions, want %d (%v)", c.name, got, c.want, rep.Bought)
		}
	}
}
