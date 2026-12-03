package plandata_test

import (
	"encoding/json"
	"testing"

	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// TASK-1137: a table whose main attack names a weapon type must say in its data how the hero gets that weapon (the
// "ammo" key), and the town plan from the class's start gear must buy it. Two builds are checked: the bow table (first
// bow skill needs a launcher the start gear lacks) and the javelin table (first skill needs a thrower the start gear has).
func TestMainAttackWeaponHasAPath(t *testing.T) {
	geartest.Need(t)
	cases := []struct {
		build, class, ammo string
		wantBuy            []string // codes AmmoPlan buys from the start gear, in order
		wantBuyGone        []string // ... after the thrown stack is gone (empty weapon hand)
	}{
		{"amazon_bow_normal30", "Amazon", "bow", []string{"sbw", "aqv"}, []string{"sbw", "aqv"}},
		{"amazon_javelin_normal30", "Amazon", "javelin", nil, []string{"jav"}},
	}
	for _, c := range cases {
		raw, err := gear.BuildJSON(c.build)
		if err != nil {
			t.Fatal(err)
		}
		var b struct {
			Ammo string `json:"ammo"`
			Main []struct {
				Skill  string `json:"skill"`
				Weapon string `json:"weapon"`
			} `json:"main_attack"`
		}
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		if b.Ammo != c.ammo {
			t.Errorf("%s: ammo path %q, want %q", c.build, b.Ammo, c.ammo)
		}
		needs := false
		for _, m := range b.Main {
			needs = needs || (m.Weapon != "" && m.Weapon != "any")
		}
		if needs && b.Ammo == "" {
			t.Errorf("%s: main attack needs a weapon type but the table declares no ammo path", c.build)
		}
		var start gear.Equipped
		for _, it := range gear.StartItems(c.class) {
			switch it.Loc {
			case "rarm":
				start.Weapon = it.Code
				if base, ok := gear.BaseByCode(it.Code); ok {
					start.WeaponQty = base.MaxStack // the start stack is full (V live smoke-amazon: 60)
				}
			case "larm":
				start.Offhand = it.Code
			}
		}
		got := codes(town.AmmoPlan(c.class, b.Ammo, start, nil))
		if !equal(got, c.wantBuy) {
			t.Errorf("%s: first buys from start gear %v, want %v", c.build, got, c.wantBuy)
		}
		bare := gear.Equipped{Offhand: start.Offhand}
		if got := codes(town.AmmoPlan(c.class, b.Ammo, bare, nil)); !equal(got, c.wantBuyGone) {
			t.Errorf("%s: buys with an empty weapon hand %v, want %v", c.build, got, c.wantBuyGone)
		}
	}
}

func codes(ps []gear.Purchase) (o []string) {
	for _, p := range ps {
		o = append(o, p.Code)
	}
	return
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
