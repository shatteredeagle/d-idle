package combat

import (
	"testing"

	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gear/geartest"
)

func TestWeaponStateOf(t *testing.T) {
	geartest.Need(t) // Equipped.Launcher and WeaponType read the game tables, which CI does not have
	cases := []struct {
		name  string
		e     gear.Equipped
		known bool
		kind  string
		ammo  string
	}{
		{"amazon bow no ammo", gear.Equipped{Weapon: "sbw", Offhand: "aqv", OffhandQty: 0}, true, WeaponLauncher, "0"},
		{"amazon bow with ammo", gear.Equipped{Weapon: "sbw", Offhand: "aqv", OffhandQty: 120}, true, WeaponLauncher, "120"},
		{"bow without quiver", gear.Equipped{Weapon: "sbw", Offhand: "buc", OffhandQty: 50}, true, WeaponLauncher, "0"},
		{"melee class sword", gear.Equipped{Weapon: "ssd", Offhand: "buc"}, true, WeaponMelee, AmmoNA},
		{"javelin stack", gear.Equipped{Weapon: "jav", WeaponQty: 33}, true, WeaponThrower, "33"},
		{"empty hand", gear.Equipped{}, true, WeaponNone, AmmoNA},
		{"item data absent", gear.Equipped{Weapon: "sbw"}, false, WeaponUnknown, WeaponUnknown},
		{"base not in table", gear.Equipped{Weapon: "zzz"}, true, WeaponUnknown, WeaponUnknown},
	}
	for _, c := range cases {
		w := WeaponStateOf(c.e, c.known)
		if w.Kind != c.kind || w.AmmoText() != c.ammo {
			t.Errorf("%s: got kind %q ammo %q, want %q %q", c.name, w.Kind, w.AmmoText(), c.kind, c.ammo)
		}
	}
	if w := WeaponStateOf(gear.Equipped{Weapon: "sbw"}, true); w.Type != "bow" {
		t.Errorf("type %q, want bow", w.Type)
	}
}

func TestFighterWeaponStateNoData(t *testing.T) {
	var f Fighter
	if w := f.WeaponState(nil); w.Kind != WeaponUnknown || w.AmmoText() != WeaponUnknown {
		t.Errorf("nil snapshot: %+v", w)
	}
}
