package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

func tgtKey(key string, a Affix) Target {
	return Target{Mon: &data.Monster{Key: key}, Affixes: a}
}

func TestPlanManaBurn(t *testing.T) {
	p := PlanForTarget(tgtKey("fallen1", AffixManaBurn), d2.Sorceress, d2.Hell, 80)
	if !p.NoMelee || !p.KillFirst || p.KeepRange < 6 || p.ManaReserve != 40 {
		t.Fatalf("%+v", p)
	}
	if n := PlanForTarget(tgtKey("fallen1", AffixManaBurn), d2.Sorceress, d2.Normal, 20); n.NoMelee {
		t.Fatalf("normal: %+v", n)
	}
	if b := PlanForTarget(tgtKey("fallen1", AffixManaBurn), d2.Barbarian, d2.Hell, 5); b.ManaReserve != 0 || b.NoMelee {
		t.Fatalf("barbarian below clvl 6 has no mana need: %+v", b)
	}
	if b := PlanForTarget(tgtKey("fallen1", AffixManaBurn), d2.Barbarian, d2.Hell, 80); b.ManaReserve != 40 || !b.NoMelee {
		t.Fatalf("barbarian from clvl 6 is a mana user: %+v", b)
	}
}

func TestPlanKiting(t *testing.T) {
	for _, a := range []Affix{AffixExtraFast, AffixTeleportation} {
		if PlanForTarget(tgtKey("x", a), d2.Sorceress, d2.Hell, 80).Kite {
			t.Fatalf("kite allowed for %v", a)
		}
	}
	if !PlanForTarget(tgtKey("x", AffixStoneSkin), d2.Sorceress, d2.Hell, 80).Kite {
		t.Fatal("stone skin may be kited")
	}
}

func TestPlanLightningAndCursed(t *testing.T) {
	p := PlanForTarget(tgtKey("x", AffixLightningEnchanted|AffixCursed), d2.Paladin, d2.Hell, 70)
	if p.KeepRange < lightningSpacing || !p.NoMelee || !p.KillFirst {
		t.Fatalf("%+v", p)
	}
	if PlanForTarget(tgtKey("x", AffixLightningEnchanted), d2.Paladin, d2.Hell, 80).NoMelee {
		t.Fatal("clvl 80 may melee")
	}
}

func TestPlanMonsterRules(t *testing.T) {
	cases := map[string]func(Plan) bool{
		"doomknight3": func(p Plan) bool { return p.KillFirst && p.KeepRange >= 5 },
		"fetish5":     func(p Plan) bool { return p.KeepRange >= dollSpacing },
		"megademon6":  func(p Plan) bool { return p.Skip },
		"unraveler4":  func(p Plan) bool { return p.KillFirst },
		"fallen1":     func(p Plan) bool { return p == Plan{Kite: true} },
	}
	for k, ok := range cases {
		if p := PlanForTarget(tgtKey(k, 0), d2.Sorceress, d2.Hell, 85); !ok(p) {
			t.Errorf("%s: %+v", k, p)
		}
	}
}

func sk(name string, e data.DamageType, cost int) SkillSpec {
	return SkillSpec{Name: name, Elem: e, Cost: cost, Kind: KindBolt}
}

func TestPickByResist(t *testing.T) {
	order := []SkillSpec{sk("Blizzard", data.Cold, 20), sk("Fire Ball", data.Fire, 20), sk("Lightning", data.Lightning, 20)}
	// magic resistant unique with cold 80, fire 20: switch to fire
	tg := &Target{HasRes: true, Res: [6]int{0, 0, 20, 90, 80, 0}}
	got, why := PickByResist(order, tg, 100, nil)
	if why != PickOK || got.Name != "Fire Ball" {
		t.Fatalf("%v %v", got.Name, why)
	}
	// mild difference keeps the preferred skill
	tg = &Target{HasRes: true, Res: [6]int{0, 0, 50, 55, 60, 0}}
	if got, _ := PickByResist(order, tg, 100, nil); got.Name != "Blizzard" {
		t.Fatalf("%v", got.Name)
	}
	// immune preferred skill falls through as before
	tg = &Target{HasRes: true, Res: [6]int{0, 0, 0, 0, 100, 0}}
	if got, _ := PickByResist(order, tg, 100, nil); got.Name != "Fire Ball" {
		t.Fatalf("%v", got.Name)
	}
	if _, why := PickByResist(order, &Target{HasRes: true, Res: [6]int{0, 0, 100, 100, 100, 0}}, 100, nil); why != PickImmune {
		t.Fatalf("%v", why)
	}
}

func TestStoneSkinPrefersElement(t *testing.T) {
	order := []SkillSpec{sk("Zeal", data.Physical, 0), sk("Holy Fire", data.Fire, 0)}
	tg := &Target{Affixes: AffixStoneSkin}
	if f := DamageFactor(order[0], tg); f != 0.5 {
		t.Fatalf("%v", f)
	}
	tg = &Target{Affixes: AffixStoneSkin, HasRes: true, Res: [6]int{0, 0, 90, 0, 0, 0}}
	// physical 0.5 vs fire 0.1: keep physical
	if got, _ := PickByResist(order, tg, 10, nil); got.Name != "Zeal" {
		t.Fatalf("%v", got.Name)
	}
}

func TestImmuneWorkaround(t *testing.T) {
	cold := &Target{HasRes: true, Res: [6]int{0, 0, 30, 0, 150, 0}}
	w := ImmuneWorkaround(d2.Sorceress, cold)
	if len(w.Skills) == 0 || w.Skills[0] != "Chain Lightning" && w.Skills[0] != "Fire Ball" {
		t.Fatalf("%+v", w)
	}
	for _, s := range w.Skills {
		if s == "Blizzard" {
			t.Fatalf("cold skill offered against cold immune: %v", w.Skills)
		}
	}
	all := &Target{HasRes: true, Elite: true, Res: [6]int{0, 0, 100, 100, 100, 0}}
	if w := ImmuneWorkaround(d2.Sorceress, all); !w.Merc || !w.Skip || len(w.Skills) != 0 {
		t.Fatalf("%+v", w)
	}
	phys := &Target{HasRes: true, Res: [6]int{100, 0, 0, 0, 0, 0}}
	w = ImmuneWorkaround(d2.Paladin, phys)
	if len(w.Skills) == 0 || w.Skills[0] == "Zeal" {
		t.Fatalf("%+v", w)
	}
}

func TestResistPenaltyAndDanger(t *testing.T) {
	if ResistPenalty(d2.Normal) != 0 || ResistPenalty(d2.Nightmare) != -40 || ResistPenalty(d2.Hell) != -100 {
		t.Fatal("penalty")
	}
	r := PlayerResists{Fire: 80, Cold: 75, Lightning: 30, Poison: 0}
	if e := r.Effective(d2.Hell); e.Fire != -20 || e.Cold != -25 || e.Lightning != -70 || e.Poison != -100 {
		t.Fatalf("%+v", e)
	}
	ts := []Target{{Affixes: AffixLightningEnchanted}}
	if got := ResistDanger(1, ts, r, d2.Hell); got != 2 {
		t.Fatalf("%d", got)
	}
	if got := ResistDanger(3, ts, r, d2.Hell); got != 3 {
		t.Fatalf("cap %d", got)
	}
	ok := PlayerResists{Fire: 75, Cold: 75, Lightning: 75}
	if got := ResistDanger(1, ts, ok, d2.Nightmare); got != 1 {
		t.Fatalf("%d", got)
	}
}

// Table from decomp37 B1 / Q5 (V read + V run): the penalty comes before the cap, the max-resist bonus raises the
// cap, the floor is -100 and the percent absorb comes last (capped at 40). Two difficulties; want is
// {fire, cold, lightning, poison}.
func TestEffectiveGameOrder(t *testing.T) {
	cases := []struct {
		name string
		r    PlayerResists
		d    d2.Difficulty
		want [4]int
	}{
		{"nightmare raw 90", PlayerResists{Fire: 90, Poison: 90}, d2.Nightmare, [4]int{50, -40, -40, 50}},
		{"hell raw 120", PlayerResists{Fire: 120, Poison: 120}, d2.Hell, [4]int{20, -100, -100, 20}},
		{"hell raw 190 max +20", PlayerResists{Fire: 190, Poison: 190, Max: d2.Resists{Fire: 20}}, d2.Hell, [4]int{90, -100, -100, 75}},
		{"hell floor", PlayerResists{Fire: -50}, d2.Hell, [4]int{-100, -100, -100, -100}},
		{"normal absorb 20 on res 50", PlayerResists{Fire: 50, AbsorbPct: d2.Resists{Fire: 20}}, d2.Normal, [4]int{60, 0, 0, 0}},
		{"absorb 60 is 40", PlayerResists{AbsorbPct: d2.Resists{Cold: 60}}, d2.Normal, [4]int{0, 40, 0, 0}},
		{"no absorb, no change", PlayerResists{Fire: 40}, d2.Normal, [4]int{40, 0, 0, 0}},
	}
	for _, c := range cases {
		g := c.r.Effective(c.d)
		if got := [4]int{g.Fire, g.Cold, g.Lightning, g.Poison}; got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// fingerMage builds a fingermage2 target with the monstats lightning resist per difficulty (V read: 50/60/100).
func fingerMage() Target {
	m := &data.Monster{Key: "fingermage2"}
	m.Res[data.Normal][data.Lightning] = 50
	m.Res[data.Nightmare][data.Lightning] = 60
	m.Res[data.Hell][data.Lightning] = 100
	return Target{Mon: m}
}

// TestPlanFingerMageByResist: melee is only forbidden where the unit is really lightning immune (Hell), for a melee
// class and a caster alike; Normal and Nightmare (resist 50/60) are fought normally.
func TestPlanFingerMageByResist(t *testing.T) {
	for _, c := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for diff, want := range map[d2.Difficulty]bool{d2.Normal: false, d2.Nightmare: false, d2.Hell: true} {
			p := PlanForBuildTarget(fingerMage(), c, "", diff, 85)
			if p.NoMelee != want || (p.KeepRange >= 5) != want {
				t.Errorf("class %v diff %v: NoMelee %v KeepRange %d, want %v", c, diff, p.NoMelee, p.KeepRange, want)
			}
		}
	}
	// the effective resist of the live stat list wins over the table row (Lightning Enchanted does not matter here)
	tg := fingerMage()
	tg.HasRes, tg.Res[data.Lightning] = true, 100
	if p := PlanForTarget(tg, d2.Paladin, d2.Normal, 20); !p.NoMelee {
		t.Errorf("live immune resist ignored: %+v", p)
	}
}
