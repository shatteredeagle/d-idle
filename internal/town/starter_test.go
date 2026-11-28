package town

import (
	"testing"

	"d2lod-bot/internal/gear"
)

// Owner decision 2026-11-28: under the player policy the weapon hand stays bot-managed only while it is empty, or (bow
// path) still holds the class start weapon from the charstats table. Amazon plus Paladin and Sorceress.
func TestStarterWeapon(t *testing.T) {
	if err := gear.Available(); err != nil {
		t.Skip(err) // CI and public forks have no extracted game tables
	}
	bow := &Town{ammoPath: "bow"}
	thrown := &Town{ammoPath: "javelin"}
	none := &Town{}
	cases := []struct {
		name  string
		t     *Town
		class string
		e     gear.Equipped
		want  bool
	}{
		{"amazon start javelin, bow path", bow, "Amazon", gear.Equipped{Weapon: "jav"}, true},
		{"amazon empty hand, thrown path", thrown, "Amazon", gear.Equipped{}, true},
		{"amazon start javelin, thrown path", thrown, "Amazon", gear.Equipped{Weapon: "jav"}, false},
		{"amazon player bow", bow, "Amazon", gear.Equipped{Weapon: "sbw"}, false},
		{"amazon player axe, bow path", bow, "Amazon", gear.Equipped{Weapon: "hax"}, false},
		{"paladin empty hand", none, "Paladin", gear.Equipped{}, true},
		{"paladin start weapon", none, "Paladin", gear.Equipped{Weapon: "ssd"}, false},
		{"sorceress empty hand", none, "Sorceress", gear.Equipped{}, true},
		{"sorceress staff", none, "Sorceress", gear.Equipped{Weapon: "sst"}, false},
	}
	for _, c := range cases {
		if got := c.t.starterWeapon(c.class, c.e); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if !bow.starterOffhand("Amazon", gear.Equipped{Offhand: "buc"}) || bow.starterOffhand("Amazon", gear.Equipped{Offhand: "kit"}) {
		t.Error("starterOffhand: start Buckler is free, a chosen shield is not")
	}
}
