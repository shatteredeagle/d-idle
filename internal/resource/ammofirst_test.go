package resource

import "testing"

// Card ammofirst: with Input.AmmoGold unset every result is today's; with it set the kit holds the arrows first.
func TestAmmoFirstKit(t *testing.T) {
	tn := Tuning{KitTPGold: 100, KitPotionGold: 30, HPFirst: 3, PovertyMargin: 60}
	base := Input{HasTP: false, Belt: Belt{}}
	for _, c := range []struct {
		name        string
		gold, ammo  int
		empty       bool
		wantPoor    bool
		wantAmmoBuy bool
		wantTP      bool
		wantHP      int
	}{
		{"off 40", 40, 0, false, true, false, false, 1},
		{"off 600", 600, 0, false, false, false, true, 3},
		{"on 40 empty", 40, 81, true, true, false, false, 0},
		{"on 100 empty", 100, 81, true, true, true, false, 0},
		{"on 100 low", 100, 81, false, true, true, false, 0},
		{"on 600 empty", 600, 81, true, false, true, true, 3},
	} {
		in := base
		in.Gold, in.AmmoGold, in.AmmoEmpty = c.gold, c.ammo, c.empty
		if p := PovertyCheck(in, tn, false); p.On != c.wantPoor {
			t.Errorf("%s: poor %v want %v (%s)", c.name, p.On, c.wantPoor, p.Reason)
		}
		k := BuyKit(in, tn)
		if k.Ammo != c.wantAmmoBuy || k.TP != c.wantTP || k.HP != c.wantHP {
			t.Errorf("%s: kit %+v want ammo %v tp %v hp %d", c.name, k, c.wantAmmoBuy, c.wantTP, c.wantHP)
		}
	}
}

// An empty quiver with no gold for it makes any one sellable item worth a trip; knob off keeps the sellMin rule.
func TestAmmoEmptySellsAnyLoot(t *testing.T) {
	in := Input{Gold: 3, Sellable: 1, InTown: true, AmmoGold: 81, AmmoEmpty: true}
	p := Poverty{On: true, Reason: "x"}
	if a := PovertyAdvice(in, p, 4); a.Action != SellTrip {
		t.Errorf("ammo empty: %v (%s), want a sell trip", a.Action, a.Reason)
	}
	in.AmmoGold, in.AmmoEmpty = 0, false
	if a := PovertyAdvice(in, p, 4); a.Action != PlayLean {
		t.Errorf("knob off: %v, want play lean", a.Action)
	}
	in.AmmoGold, in.AmmoEmpty, in.Sellable = 81, true, 0
	if a := PovertyAdvice(in, p, 4); a.Action != PlayLean {
		t.Errorf("nothing to sell: %v, want play lean", a.Action)
	}
}
