package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// barbweapon: a clvl 9 Barbarian swinging the starting Hand Axe (3-6) with a few thousand gold, far under the armor
// reserve, still buys the vendor's better one-hand weapon; the gear chore fires for it ("(not needed)" in the G1 retry).
func TestShopBuysBetterOneHandWeapon(t *testing.T) {
	for _, tc := range []struct {
		name string
		cls  d2.Class
	}{{"barbarian", d2.Barbarian}, {"paladin", d2.Paladin}} {
		r := shopRig(t, tc.cls, 2500, map[string]int{"hax": d2.BodyRHand}, "mac", "scp", "ssd")
		r.W.Player.Level = 9
		r.Env.Tune.Resource.EarlyGearMax = 15
		s, _ := r.W.Snapshot()
		if !r.T.NeedShopUpgrade(s) {
			t.Fatalf("%s: the gear shop is not needed with a better weapon on sale", tc.name)
		}
		out, err := r.T.ShopUpgrades(context.Background())
		if err != nil || len(out.Equipped) != 1 {
			t.Fatalf("%s: out %+v err %v", tc.name, out, err)
		}
		w := wornBody(r, d2.BodyRHand)
		if w == nil || w.Class == codeClass(r, "hax") || w.Class == codeClass(r, "ssd") && tc.cls == d2.Barbarian {
			t.Errorf("%s: worn %+v, want a weapon with more base damage than the Hand Axe", tc.name, w)
		}
	}
}

// The gain bar holds: a base that adds under loot.MinMeleeGain, a two-hander, a launcher and a worn two-hander change
// nothing, and the shop is not needed when gold cannot pay even the cheapest better weapon.
func TestShopWeaponNoGainNoBuy(t *testing.T) {
	for _, tc := range []struct {
		name  string
		worn  string
		stock []string
		gold  int
	}{
		{"equal base", "hax", []string{"hax"}, 2500},
		{"two-hander stock", "hax", []string{"gsd"}, 2500},
		{"launcher stock", "hax", []string{"sbw"}, 2500},
		{"worn two-hander", "gsd", []string{"scp"}, 2500},
		{"broke", "hax", []string{"scp"}, 40},
	} {
		r := shopRig(t, d2.Barbarian, tc.gold, map[string]int{tc.worn: d2.BodyRHand}, tc.stock...)
		before := wornBody(r, d2.BodyRHand).Class
		out, err := r.T.ShopUpgrades(context.Background())
		if err != nil || len(out.Equipped) != 0 || r.W.Player.Gold != tc.gold {
			t.Errorf("%s: out %+v err %v gold %d", tc.name, out, err, r.W.Player.Gold)
		}
		if w := wornBody(r, d2.BodyRHand); w == nil || w.Class != before {
			t.Errorf("%s: weapon changed to %+v", tc.name, w)
		}
	}
}
