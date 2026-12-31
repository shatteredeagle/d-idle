package gear

import (
	"strings"
	"testing"
)

// TestSecondWeaponForOneHand2h runs the knob for two builds: the Barbarian (Double Swing pair, 2hs is 1or2handed) and the
// Paladin control (Smite needs no pair). Knob 0 is SecondWeapon exactly.
func TestSecondWeaponForOneHand2h(t *testing.T) {
	fakeTables(t)
	tab.Skills["Double Swing"] = skillRow{Class: "bar", ItypeA: []string{"mele"}, ItypeB: []string{"mele"}}
	tab.Skills["Bash"] = skillRow{Class: "bar", ItypeA: []string{"mele"}}
	tab.Skills["Smite"] = skillRow{Class: "pal", ItypeA: []string{"shld"}}
	tab.Skills["Blessed Hammer"] = skillRow{Class: "pal"}
	tab.Bases["2hs"] = Base{Type: "swor", TwoHanded: true, OneOrTwo: true, MinDam: 3, MaxDam: 9}
	tab.Bases["gax"] = Base{Type: "axe", TwoHanded: true} // a true two-hander
	const barb, pal = "barbarian_melee_normal30", "paladin_hammerdin_endgame90"
	cases := []struct {
		name    string
		build   string
		clvl    int
		e       Equipped
		pack    []string
		off, on string
	}{
		{"2hs as the second weapon", barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"2hs"}, "", "2hs"},
		{"2hs main hand takes the axe", barb, 20, Equipped{Weapon: "2hs"}, []string{"hax"}, "", "hax"},
		{"true two-hander never", barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"gax"}, "", ""},
		{"true two-hander main hand never", barb, 20, Equipped{Weapon: "gax"}, []string{"hax"}, "", ""},
		{"one-hander still wins when first", barb, 20, Equipped{Weapon: "ssd"}, []string{"hax", "2hs"}, "hax", "hax"},
		{"Bash level needs no pair", barb, 10, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"2hs"}, "", ""},
		{"paladin control unchanged", pal, 30, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"2hs", "hax"}, "", ""},
	}
	for _, c := range cases {
		off, err := SecondWeaponFor(c.build, c.clvl, c.e, c.pack, false)
		if err != nil || off != c.off || off != SecondWeapon(c.build, c.clvl, c.e, c.pack) {
			t.Errorf("%s knob 0: got %q (%v) want %q", c.name, off, err, c.off)
		}
		on, err := SecondWeaponFor(c.build, c.clvl, c.e, c.pack, true)
		if err != nil || on != c.on {
			t.Errorf("%s knob 1: got %q (%v) want %q", c.name, on, err, c.on)
		}
	}
	// the result is castable
	if ok, why := SkillUsable("Double Swing", Equipped{Weapon: "ssd", Offhand: "2hs"}); !ok {
		t.Errorf("Double Swing unusable with the 2hs pair: %s", why)
	}
	if got := OneHandAvgDamage("2hs"); got != 6 {
		t.Errorf("one-hand damage %v want 6", got)
	}
}

// A pair skill of a class with no row in onehand2h.json is an error naming the class, never a silent default.
func TestSecondWeaponForUnknownClass(t *testing.T) {
	fakeTables(t)
	tab.Skills["Double Swing"] = skillRow{Class: "xyz", ItypeA: []string{"mele"}, ItypeB: []string{"mele"}}
	_, err := SecondWeaponFor("barbarian_melee_normal30", 20, Equipped{Weapon: "ssd"}, []string{"hax"}, true)
	if err == nil || !strings.Contains(err.Error(), `"xyz"`) {
		t.Errorf("err %v", err)
	}
	if got, err := SecondWeaponFor("barbarian_melee_normal30", 20, Equipped{Weapon: "ssd"}, []string{"hax"}, false); err != nil || got != "hax" {
		t.Errorf("knob 0 must not read the class table: %q %v", got, err)
	}
}
