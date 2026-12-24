package town_test

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// shopRig is a hero of class cls wearing worn (base code at body slot) with gold in the pack and the stock at Charsi.
func shopRig(t *testing.T, cls d2.Class, gold int, worn map[string]int, stock ...string) *rig {
	geartest.Need(t)
	r := newRig(t)
	r.W.Player.Class, r.W.Player.Level, r.W.Player.Gold = cls, 20, gold
	r.W.Player.Strength, r.W.Player.Dexterity = 90, 90
	for code, body := range worn {
		u := r.W.Add(code, d2.ContEquipment, 0, 0)
		u.Item.Body = body
		r.W.Items[len(r.W.Items)-1] = u
	}
	r.W.Stock(r.Charsi, stock...)
	return r
}

func wornBody(r *rig, body int) *d2.Unit {
	s, _ := r.W.Snapshot()
	return s.Inventory.Equipped(body)
}

// slshop (M6): the Amazon wearing the starting Short Bow buys the Hunter's Bow when the gold stays above the reserve.
func TestShopUpgradesAmazonBow(t *testing.T) {
	r := shopRig(t, d2.Amazon, 10000+6000, map[string]int{"sbw": d2.BodyRHand}, "hbw", "ssd")
	out, err := r.T.ShopUpgrades(context.Background())
	if err != nil || len(out.Equipped) != 1 {
		t.Fatalf("out %+v err %v", out, err)
	}
	if w := wornBody(r, d2.BodyRHand); w == nil || w.Class != codeClass(r, "hbw") {
		t.Fatalf("worn %+v, want the Hunter's Bow", w)
	}
	if r.W.Player.Gold < 10000 {
		t.Fatalf("gold %d fell below the reserve", r.W.Player.Gold)
	}
}

// The Paladin buys body armor, not a bow, with the same rule.
func TestShopUpgradesPaladinArmor(t *testing.T) {
	r := shopRig(t, d2.Paladin, 10000+6000, map[string]int{"qui": d2.BodyTorso}, "stu", "hbw")
	out, err := r.T.ShopUpgrades(context.Background())
	if err != nil || len(out.Equipped) != 1 {
		t.Fatalf("out %+v err %v", out, err)
	}
	if a := wornBody(r, d2.BodyTorso); a == nil || a.Class != codeClass(r, "stu") {
		t.Fatalf("worn %+v, want studded leather", a)
	}
	if wornBody(r, d2.BodyRHand) != nil {
		t.Fatal("a weapon was bought")
	}
}

// Gold that would drop below the reserve of the difficulty buys nothing; the reserve rises with the difficulty.
func TestShopUpgradesKeepsTheReserve(t *testing.T) {
	for _, tc := range []struct {
		diff d2.Difficulty
		gold int
		want bool
	}{
		{d2.Normal, 10000 + 100, false},
		{d2.Normal, 10000 + 6000, true},
		{d2.Nightmare, 10000 + 6000, false},
		{d2.Nightmare, 20000 + 6000, true},
		{d2.Hell, 20000 + 6000, false},
		{d2.Hell, 30000 + 6000, true},
	} {
		r := shopRig(t, d2.Paladin, tc.gold, map[string]int{"qui": d2.BodyTorso}, "stu")
		r.W.Player.Difficulty = tc.diff
		out, err := r.T.ShopUpgrades(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got := len(out.Equipped) == 1; got != tc.want {
			t.Errorf("difficulty %v gold %d: bought %v, want %v (%+v)", tc.diff, tc.gold, got, tc.want, out)
		}
		if tc.want == false && r.W.Player.Gold != tc.gold {
			t.Errorf("gold changed without a purchase: %d", r.W.Player.Gold)
		}
	}
}

// The player gear policy (resource.gearDecisions 0) buys nothing; an unknown difficulty is an error that names it.
func TestShopUpgradesLocksAndErrors(t *testing.T) {
	r := shopRig(t, d2.Paladin, 50000, map[string]int{"qui": d2.BodyTorso}, "stu")
	r.Env.Tune.Resource.GearDecisions = 0
	if out, err := r.T.ShopUpgrades(context.Background()); err != nil || len(out.Equipped) != 0 || r.W.Player.Gold != 50000 {
		t.Fatalf("player policy bought: %+v %v", out, err)
	}
	r.Env.Tune.Resource.GearDecisions = 1
	r.W.Player.Difficulty = d2.Difficulty(7)
	if _, err := r.T.ShopUpgrades(context.Background()); !errors.Is(err, town.ErrNoGearReserve) {
		t.Fatalf("err %v, want ErrNoGearReserve", err)
	}
}

// The chore list buys the upgrade only when a better wearable is affordable above the reserve; the human lock buys nothing.
func TestChoresShopGearOnlyAboveReserve(t *testing.T) {
	for _, tc := range []struct {
		name string
		gold int
		lock int
		want bool
	}{
		{"affordable", 10000 + 6000, 1, true},
		{"below reserve", 10000 + 100, 1, false},
		{"human lock", 10000 + 6000, 0, false},
	} {
		r := shopRig(t, d2.Paladin, tc.gold, map[string]int{"qui": d2.BodyTorso}, "stu")
		r.Env.Tune.Resource.GearDecisions = tc.lock
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{}); err != nil {
			t.Fatal(err)
		}
		a := wornBody(r, d2.BodyTorso)
		if got := a != nil && a.Class == codeClass(r, "stu"); got != tc.want {
			t.Errorf("%s: studded leather worn %v, want %v", tc.name, got, tc.want)
		}
	}
}
