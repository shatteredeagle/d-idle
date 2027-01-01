package gear

import (
	"strings"
	"testing"
)

// fakeTables swaps in a made-up game (no MPQ needed, so these tests also run in CI): swords and axes are melee, javelins
// are melee and thrown (V run decomp80: comb is under mele), a shield is not.
func fakeTables(t *testing.T) {
	t.Helper()
	once.Do(func() {})
	oldTab, oldErr := tab, loadErr
	tab = table{
		Types: map[string]typeRow{
			"mele": {}, "swor": {Equiv: []string{"mele"}}, "axe": {Equiv: []string{"mele"}},
			"thro": {}, "jave": {Equiv: []string{"thro", "mele"}, Throwable: true},
			"shld": {}, "miss": {}, "bow": {Equiv: []string{"miss"}},
		},
		Bases: map[string]Base{
			"ssd": {Type: "swor"}, "2hs": {Type: "swor", TwoHanded: true}, "hax": {Type: "axe"}, "buc": {Type: "shld"},
			"jav": {Type: "jave", Stackable: true}, "sbw": {Type: "bow"},
		},
		Skills: map[string]skillRow{
			"Fakeswing": {Class: "bar", ItypeA: []string{"mele"}, ItypeB: []string{"mele"}},
			"Fakethrow": {Class: "bar", ItypeA: []string{"thro"}, ItypeB: []string{"thro"}},
			"Fakebash":  {Class: "bar", ItypeA: []string{"mele"}},
			"Fakesmite": {Class: "pal", ItypeA: []string{"shld"}},
		},
	}
	loadErr = nil
	t.Cleanup(func() { tab, loadErr = oldTab, oldErr })
}

func TestSkillUsableNeedsBothHands(t *testing.T) {
	fakeTables(t)
	cases := []struct {
		skill string
		e     Equipped
		want  bool
	}{
		{"Fakeswing", Equipped{Weapon: "ssd", Offhand: "hax"}, true},
		{"Fakeswing", Equipped{Weapon: "2hs", Offhand: "ssd"}, true}, // a two-hand sword is one item type like any other
		{"Fakeswing", Equipped{Weapon: "ssd"}, false},
		{"Fakeswing", Equipped{Weapon: "ssd", Offhand: "buc"}, false},
		{"Fakeswing", Equipped{Weapon: "2hs"}, false},
		{"Fakeswing", Equipped{}, false},
		{"Fakeswing", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "ssd"}, true}, // javelins are melee too
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "jav"}, true},
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "ssd"}, false},
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3}, false},
		{"Fakebash", Equipped{Weapon: "ssd"}, true}, // one-hand skills unaffected
		{"Fakebash", Equipped{Weapon: "ssd", Offhand: "buc"}, true},
		{"Fakesmite", Equipped{Weapon: "ssd", Offhand: "buc"}, true},
		{"Unknown", Equipped{}, true},
	}
	for _, c := range cases {
		ok, why := SkillUsable(c.skill, c.e)
		if ok != c.want {
			t.Errorf("%s %+v = %v (%s)", c.skill, c.e, ok, why)
		}
	}
	if _, why := SkillUsable("Fakeswing", Equipped{Weapon: "ssd", Offhand: "buc"}); why == "" ||
		!strings.Contains(why, "cannot cast Fakeswing") || !strings.Contains(why, "both hands") {
		t.Errorf("message %q", why)
	}
}

// TestDualWieldSecondWeapon runs the off-hand policy for two builds: the Barbarian (main attack Double Swing from clvl 18, needs
// a pair) and the Paladin (Smite, a shield skill, needs none). The build rows are the real plandata ones.
func TestDualWieldSecondWeapon(t *testing.T) {
	fakeTables(t)
	tab.Skills["Double Swing"] = skillRow{Class: "bar", ItypeA: []string{"mele"}, ItypeB: []string{"mele"}}
	tab.Skills["Bash"] = skillRow{Class: "bar", ItypeA: []string{"mele"}}
	tab.Skills["Smite"] = skillRow{Class: "pal", ItypeA: []string{"shld"}}
	tab.Skills["Blessed Hammer"] = skillRow{Class: "pal"}
	const barb, pal = "barbarian_melee_normal30", "paladin_hammerdin_endgame90"
	cases := []struct {
		name  string
		build string
		clvl  int
		e     Equipped
		pack  []string
		want  string
	}{
		{"barb wears second axe over shield", barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"buc", "hax"}, "hax"},
		{"barb empty hand", barb, 20, Equipped{Weapon: "ssd"}, []string{"hax"}, "hax"},
		{"barb keeps shield with no second weapon", barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"buc", "sbw"}, ""},
		{"barb skips a two-hander", barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"2hs"}, ""},
		{"barb pair already worn", barb, 20, Equipped{Weapon: "ssd", Offhand: "hax"}, []string{"ssd"}, ""},
		{"barb two-hander main hand", barb, 20, Equipped{Weapon: "2hs"}, []string{"hax"}, ""},
		{"barb Bash level keeps the shield", barb, 10, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"hax"}, ""},
		{"paladin does nothing", pal, 30, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"hax"}, ""},
		{"paladin Smite level does nothing", pal, 5, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"hax"}, ""},
	}
	for _, c := range cases {
		if got := SecondWeapon(c.build, c.clvl, c.e, c.pack); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
	e := Equipped{Weapon: "ssd", Offhand: SecondWeapon(barb, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"hax"})}
	if ok, why := SkillUsable("Double Swing", e); !ok {
		t.Errorf("Double Swing unusable after the swap: %s", why)
	}
	if NeedsPair("no_such_build", 20) {
		t.Error("unknown build must not need a pair")
	}
}

// TestDualWieldFallbackForTablesWithoutMainAttack: the SoloLeveling Barbarian table has no main_attack rows, so the pair
// rule comes from dualwield.json (class row) and starts at the skill's reqlevel. A Paladin table and an unknown table
// stay on the shield.
func TestDualWieldFallbackForTablesWithoutMainAttack(t *testing.T) {
	fakeTables(t)
	tab.Skills["Double Swing"] = skillRow{Class: "bar", ReqLevel: 6, ItypeA: []string{"mele"}, ItypeB: []string{"mele"}}
	const slBarb, slPal = "sololeveling_barbarian_start", "sololeveling_paladin_start"
	e := Equipped{Weapon: "hax", Offhand: "buc"}
	pack := []string{"buc", "ssd"}
	if got := SecondWeapon(slBarb, 9, e, pack); got != "ssd" {
		t.Errorf("SL barbarian clvl 9: got %q, want the second one-hand weapon over the shield", got)
	}
	if got := SecondWeapon(slBarb, 5, e, pack); got != "" {
		t.Errorf("SL barbarian clvl 5 (Double Swing not learnable): got %q", got)
	}
	if got := SecondWeapon(slBarb, 9, e, []string{"buc", "2hs"}); got != "" {
		t.Errorf("a two-hander must not take the off-hand: %q", got)
	}
	for _, b := range []string{slPal, "no_such_build"} {
		if NeedsPair(b, 20) || SecondWeapon(b, 20, e, pack) != "" {
			t.Errorf("%s must keep the shield", b)
		}
	}
	if ok, why := SkillUsable("Double Swing", Equipped{Weapon: "hax", Offhand: SecondWeapon(slBarb, 9, e, pack)}); !ok {
		t.Errorf("Double Swing unusable once the pair is worn: %s", why)
	}
	if ok, _ := SkillUsable("Double Swing", e); ok {
		t.Error("Double Swing must stay unusable with a shield")
	}
}

// TestPairSkillWithoutTables: with no game tables a plan table outside buildNames answers "no pair" and does not panic
// (the merge gate runs without tables).
func TestPairSkillWithoutTables(t *testing.T) {
	once.Do(func() {})
	oldTab, oldErr := tab, loadErr
	tab, loadErr = table{}, ErrNoTables
	t.Cleanup(func() { tab, loadErr = oldTab, oldErr })
	for _, b := range []string{"sololeveling_barbarian_start", "sololeveling_paladin_start", "no_such_build"} {
		if NeedsPair(b, 20) || SecondWeapon(b, 20, Equipped{Weapon: "ssd", Offhand: "buc"}, []string{"hax"}) != "" {
			t.Errorf("%s: want no pair without tables", b)
		}
	}
}
