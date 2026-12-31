package loot_test

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loot"
)

// weaponKept builds a hero of cls wearing the base code worn in the main hand (and the offhand codes in the pair hand),
// then judges a ground item of base code and quality q by the pickit and by the rules engine; both must agree.
func weaponKept(t *testing.T, cls d2.Class, worn string, offhand []string, code string, q int) bool {
	t.Helper()
	l, r := newLooter(t)
	r.Env.Tune.Resource.GearDecisions = 1 // the bot wears what it keeps; with the player deciding gear the rule is off
	w := r.W
	w.Player.Class, w.Player.Level, w.Player.Gold = cls, 12, 5000
	w.Player.Strength, w.Player.Dexterity = 80, 60
	w.Add(worn, d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	for _, c := range offhand {
		w.Add(c, d2.ContEquipment, 0, 0).Item.Body = d2.BodyLHand
	}
	u := w.AddGround(code, q, 6021, 4931)
	legacy := l.EvaluateUnit(u).Wanted()

	r.Env.Tune.Loot.RulesEngine = loot.StageGround
	s, err := w.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	p := l.ShadowPass(s, 30, 10)
	if p == nil {
		t.Fatal("no engine pass")
	}
	v, ok := p.GroundVerdict(u, nil)
	if !ok {
		t.Fatal("engine failed")
	}
	if eng := v.Wanted(); eng != legacy {
		t.Errorf("%v worn %s item %s q%d: pickit %v, engine %v (%s)", cls, worn, code, q, legacy, eng, v.Reason)
	}
	return legacy
}

// barbweapon: the Barbarian wearing the starting Hand Axe (3-6) keeps a ground Scepter (superior and normal), what the hero could not use or would not swing stays on the ground.
func TestBarbarianKeepsBetterOneHandWeapon(t *testing.T) {
	for _, tc := range []struct {
		name string
		code string
		q    int
		want bool
	}{
		{"scepter normal", "scp", d2.QualityNormal, true},
		{"scepter superior", "scp", d2.QualitySuperior, true},
		{"scepter low quality", "scp", d2.QualityLow, false},
		{"same axe", "hax", d2.QualityNormal, false},
		{"two-hander", "gsd", d2.QualityNormal, false},
		{"javelin", "jav", d2.QualityNormal, false},
		{"short bow", "sbw", d2.QualityNormal, false},
		{"assassin katar needs class", "ktr", d2.QualityNormal, false},
	} {
		if got := weaponKept(t, d2.Barbarian, "hax", nil, tc.code, tc.q); got != tc.want {
			t.Errorf("%s: kept %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A hero whose weapon is already the better one leaves the lesser base on the ground, and a two-hander in the hand or a
// launcher never triggers the rule (the rule is the worn base, not a class check).
func TestWeaponUpgradeFollowsTheWornBase(t *testing.T) {
	if weaponKept(t, d2.Barbarian, "scp", nil, "hax", d2.QualityNormal) {
		t.Error("an axe kept over a Scepter")
	}
	if weaponKept(t, d2.Barbarian, "gsd", nil, "scp", d2.QualityNormal) {
		t.Error("a one-hander kept over a worn two-hander")
	}
	if weaponKept(t, d2.Amazon, "sbw", nil, "scp", d2.QualityNormal) {
		t.Error("a melee weapon kept over a worn bow")
	}
	// the pair weapon counts: a Scepter in the main hand and a Hand Axe in the pair hand still want a second Scepter
	if !weaponKept(t, d2.Barbarian, "scp", []string{"hax"}, "scp", d2.QualityNormal) {
		t.Error("the weak pair weapon was not upgraded")
	}
}

// Second classes follow the same rule with their own requirements.
func TestWeaponUpgradeSecondClass(t *testing.T) {
	if !weaponKept(t, d2.Paladin, "hax", nil, "scp", d2.QualityNormal) {
		t.Error("the Paladin did not keep a Scepter over a Hand Axe")
	}
	if weaponKept(t, d2.Sorceress, "hax", nil, "scp", d2.QualityNormal) {
		t.Error("a class whose skills do not run on a weapon (resource.NeedsWeapon) keeps no melee upgrade")
	}
	if !weaponKept(t, d2.Assassin, "hax", nil, "scp", d2.QualityNormal) {
		t.Error("the Assassin did not keep a better one-hander")
	}
}

// The player gear policy (resource.gearDecisions 0, the default) never keeps a weapon for an upgrade: nothing would wear it.
func TestWeaponUpgradeOffUnderPlayerGear(t *testing.T) {
	l, r := newLooter(t)
	r.Env.Tune.Resource.GearDecisions = 0
	w := r.W
	w.Player.Class, w.Player.Level, w.Player.Strength, w.Player.Dexterity = d2.Barbarian, 12, 80, 60
	w.Add("hax", d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	if l.EvaluateUnit(w.AddGround("scp", d2.QualityNormal, 6021, 4931)).Wanted() {
		t.Fatal("a weapon was kept while the player decides gear")
	}
}
