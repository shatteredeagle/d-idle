package merc

import (
	"strings"
	"testing"
)

func owned(class, level int) MercState {
	return MercState{Known: true, Owned: true, Alive: true, Class: class, Level: level, Str: 60, Dex: 50, StatsKnown: true, LifePct: 100}
}

func cap(def int) Item {
	return Item{Name: "Cap", Kind: KindHelm, Identified: true, Defense: def, W: 2, H: 2}
}

func TestScore(t *testing.T) {
	// SoloPlay mercscore on the stats Item carries: 1 + def*0.05 + life*2 + res*1.625 + (min+max)*3 (DynamicTiers.js:8-60).
	// Two hireling classes, one Desert (secondary damage in SoloPlay) and one Rogue (primary): the weights are the same table row.
	for _, class := range []int{ClassDesert, ClassRogue} {
		for _, c := range []struct {
			name string
			it   Item
			want float64
		}{
			{"empty", Item{}, 1},
			{"defense", Item{Defense: 100}, 6},
			{"life", Item{Life: 10}, 21},
			{"damage", Item{DmgMin: 10, DmgMax: 20}, 91},
			{"res counts at every difficulty", Item{Res: 20}, 33.5},
			{"no socket or ethereal bonus", Item{Sockets: 2, Ethereal: true}, 1},
		} {
			got, err := Score(class, c.it)
			if err != nil || got != c.want {
				t.Errorf("class %d %s: %v %v, want %v", class, c.name, got, err, c.want)
			}
		}
	}
}

func TestScoreUnknownClass(t *testing.T) {
	_, err := Score(999, Item{Defense: 10})
	if err == nil || !strings.Contains(err.Error(), "999") {
		t.Errorf("want an error naming the class, got %v", err)
	}
	m := owned(999, 10)
	if ch := EquipIfBetter(m, SlotHelm, cap(100), Normal, DefaultKnobs()); ch.Do {
		t.Errorf("unknown class equipped: %+v", ch)
	}
}

func TestAllowed(t *testing.T) {
	bow, spear, sword, shield := Item{Kind: KindBow}, Item{Kind: KindSpear}, Item{Kind: KindSword1H}, Item{Kind: KindShield}
	for _, c := range []struct {
		class int
		slot  Slot
		it    Item
		want  bool
	}{
		{ClassRogue, SlotWeapon, bow, true}, {ClassRogue, SlotWeapon, spear, false}, {ClassRogue, SlotWeapon, sword, false},
		{ClassDesert, SlotWeapon, spear, true}, {ClassDesert, SlotWeapon, bow, false},
		{ClassIronWolf, SlotWeapon, sword, true}, {ClassIronWolf, SlotShield, shield, true}, {ClassDesert, SlotShield, shield, false},
		{ClassBarb, SlotWeapon, sword, true}, {ClassBarb, SlotWeapon, Item{Kind: KindAxe1H}, false},
		{ClassRogue, SlotHelm, Item{Kind: KindHelm}, true}, {ClassRogue, SlotHelm, Item{Kind: KindArmor}, false},
		{ClassDesert, SlotArmor, Item{Kind: KindArmor}, true}, {ClassDesert, SlotArmor, Item{Kind: KindHelm}, false},
		{999, SlotWeapon, bow, false},
	} {
		if got := Allowed(c.class, c.slot, c.it); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestMeetsReq(t *testing.T) {
	m := owned(ClassRogue, 10)
	base := Item{Identified: true, ReqLevel: 10, ReqStr: 60, ReqDex: 50}
	noStats := m
	noStats.StatsKnown = false
	for _, c := range []struct {
		name   string
		it     Item
		m      MercState
		strDex bool
		ok     bool
		why    string
	}{
		{"exact", base, m, true, true, "ok"},
		{"level", Item{Identified: true, ReqLevel: 11}, m, false, false, "level"},
		{"str", Item{Identified: true, ReqStr: 61}, m, true, false, "str"},
		{"str ignored", Item{Identified: true, ReqStr: 61}, m, false, true, "ok"},
		{"dex", Item{Identified: true, ReqDex: 51}, m, true, false, "dex"},
		{"stats unknown fails closed", base, noStats, true, false, "stats unknown"},
		{"stats unknown level only", base, noStats, false, true, "ok"},
		{"unidentified", Item{}, m, false, false, "unidentified"},
		{"broken", Item{Identified: true, Broken: true}, m, false, false, "broken"},
	} {
		if r := MeetsReq(c.it, c.m, c.strDex); r.OK != c.ok || r.Reason != c.why {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

func TestEquipIfBetter(t *testing.T) {
	k := DefaultKnobs()
	m := owned(ClassDesert, 10)
	worn := cap(200)
	m.Gear[SlotHelm] = &worn
	for _, c := range []struct {
		name string
		m    MercState
		slot Slot
		cand Item
		do   bool
		why  string
		gain int
	}{
		{"empty slot", owned(ClassDesert, 10), SlotHelm, cap(30), true, "empty slot", 0},
		{"empty worthless", owned(ClassDesert, 10), SlotHelm, cap(0), false, "worthless", 0},
		{"gain 18 pct", m, SlotHelm, cap(240), true, "better by 18%", 18},
		{"gain 9 pct", m, SlotHelm, cap(220), false, "gain 9% < 10%", 9},
		{"worse", m, SlotHelm, cap(180), false, "gain -9% < 10%", -9},
		{"much better", m, SlotHelm, cap(400), true, "better by 90%", 90},
		{"wrong slot kind", m, SlotArmor, cap(100), false, "not allowed", 0},
		{"unidentified", m, SlotHelm, Item{Kind: KindHelm, Defense: 99}, false, "unidentified", 0},
		{"level too high", m, SlotHelm, Item{Kind: KindHelm, Identified: true, Defense: 99, ReqLevel: 30}, false, "level", 0},
		{"str too high", m, SlotHelm, Item{Kind: KindHelm, Identified: true, Defense: 99, ReqStr: 90}, false, "str", 0},
		{"not owned", MercState{Known: true}, SlotHelm, cap(99), false, ReasonUnknown, 0},
		{"life wins", m, SlotHelm, Item{Kind: KindHelm, Identified: true, Defense: 100, Life: 10}, true, "better by 136%", 136},
	} {
		ch := EquipIfBetter(c.m, c.slot, c.cand, Normal, k)
		if ch.Do != c.do || ch.Reason != c.why || ch.GainPct != c.gain {
			t.Errorf("%s: %+v", c.name, ch)
		}
	}
	// the rule moves with the knob
	k.SwapGainPct = 50
	if EquipIfBetter(m, SlotHelm, cap(240), Normal, k).Do {
		t.Error("20% gain passes a 50% rule")
	}
	// worn item worth nothing is replaced by anything of value
	z := cap(0)
	m.Gear[SlotHelm] = &z
	if ch := EquipIfBetter(m, SlotHelm, cap(1), Normal, DefaultKnobs()); !ch.Do {
		t.Errorf("%+v", ch)
	}
}

func TestPlanStrip(t *testing.T) {
	m := owned(ClassDesert, 10)
	if p := PlanStrip(m, 40); len(p.Steps) != 0 || p.CellsNeeded != 0 || p.StashCells != 0 {
		t.Errorf("empty merc: %+v", p)
	}
	h, a, w := Item{Name: "Helm", W: 2, H: 2}, Item{Name: "Armor", W: 2, H: 3}, Item{Name: "Polearm", W: 2, H: 4}
	m.Gear[SlotHelm], m.Gear[SlotArmor], m.Gear[SlotWeapon] = &h, &a, &w
	for _, c := range []struct{ free, stash int }{{40, 0}, {18, 0}, {10, 8}, {0, 18}, {-1, 18}} {
		p := PlanStrip(m, c.free)
		if p.CellsNeeded != 18 || p.StashCells != c.stash || len(p.Steps) != 3 {
			t.Errorf("free %d: %+v", c.free, p)
		}
		if p.Steps[0].Slot != SlotWeapon || p.Steps[2].Slot != SlotHelm {
			t.Errorf("order %+v", p.Steps)
		}
	}
	if (Item{}).Cells() != 1 {
		t.Error("unknown footprint counts one cell")
	}
}

func TestShouldGiveHealing(t *testing.T) {
	k := DefaultKnobs()
	m := owned(ClassRogue, 10)
	at := func(l int) MercState { s := m; s.LifePct = l; return s }
	fight := PotionCtx{HealingPotions: 3}
	for _, c := range []struct {
		name string
		m    MercState
		c    PotionCtx
		want bool
	}{
		{"74", at(74), fight, true}, {"75", at(75), fight, false}, {"1", at(1), fight, true},
		{"dead", func() MercState { s := at(10); s.Alive = false; return s }(), fight, false},
		{"zero life unread", at(0), fight, false},
		{"trivial fight", at(10), PotionCtx{FightTrivial: true, HealingPotions: 3}, false},
		{"no potion", at(10), PotionCtx{}, false}, {"unknown", MercState{LifePct: 10}, fight, false},
	} {
		if got := ShouldGiveHealing(c.m, c.c, k); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if BuyPotionsForMerc() {
		t.Error("never buy for the merc")
	}
}

// TestScoreExtraTerms checks each added term on two classes (Rogue: primary damage; Desert: secondary).
func TestScoreExtraTerms(t *testing.T) {
	for _, c := range []struct {
		name string
		it   Item
		want float64
	}{
		{"ias", Item{IAS: 20}, 71},
		{"ar", Item{AttackRating: 100}, 51},
		{"cb", Item{CrushingBlow: 10}, 31},
		{"ow", Item{OpenWounds: 10}, 31},
		{"ll", Item{LifeLeech: 5}, 8.5},
		{"fhr", Item{FHR: 10}, 31},
		{"regen", Item{Regen: 5}, 11},
		{"str dex", Item{Str: 10, Dex: 10}, 31},
		{"all skills", Item{AllSkills: 1}, 181},
		{"ele dmg", Item{EleDmg: 10}, 21},
		{"auras", Item{AuraConviction: 1, AuraMeditation: 1, AuraFade: 1}, 2101},
		{"on attack curses", Item{AmplifyAttack: 10, DecrepifyAttack: 10}, 151},
		{"on strike curses", Item{AmplifyStrike: 10, DecrepifyStrike: 10}, 111},
		{"per-element res", Item{ResFire: 10, ResLight: 10, ResCold: 10, ResPoison: 10}, 66},
		{"per-element replaces the sum", Item{Res: 40, ResFire: 10}, 21},
		{"runeword base", Item{RunewordBase: true, Life: 50, Defense: 100}, -1},
	} {
		for _, class := range []int{ClassRogue, ClassDesert} {
			got, err := Score(class, c.it)
			if err != nil || got != c.want {
				t.Errorf("class %d %s: %v %v, want %v", class, c.name, got, err, c.want)
			}
		}
	}
}

func TestScoreDamageBlock(t *testing.T) {
	it := Item{DmgMin: 10, DmgMax: 20, SecDmgMin: 1, SecDmgMax: 3}
	for _, c := range []struct {
		class int
		want  float64
	}{
		{ClassRogue, 91}, {ClassIronWolf, 91}, // primary
		{ClassDesert, 13}, {ClassBarb, 13}, // secondary
	} {
		if got, _ := Score(c.class, it); got != c.want {
			t.Errorf("class %d: %v, want %v", c.class, got, c.want)
		}
	}
	// V (:68): a Barbarian with either secondary value 0 reads the primary block
	for _, b := range []Item{{DmgMin: 10, DmgMax: 20}, {DmgMin: 10, DmgMax: 20, SecDmgMin: 5}} {
		if got, _ := Score(ClassBarb, b); got != 91 {
			t.Errorf("barb %+v: %v, want 91", b, got)
		}
	}
	// shim (not in the JS): a Desert with no secondary block scores the primary one
	if got, _ := Score(ClassDesert, Item{DmgMin: 10, DmgMax: 20}); got != 91 {
		t.Errorf("desert without secondary: %v", got)
	}
}
