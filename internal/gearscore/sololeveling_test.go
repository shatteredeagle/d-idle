package gearscore

import "testing"

// Fixed item sets: which piece SoloLeveling's tier formula prefers for each class (weights.json, SOURCES.md).
func pick(t *testing.T, h Hero, slot string, a, b Item) string {
	t.Helper()
	w := load(t)
	ra, err := w.Score(a, h, nil)
	if err != nil {
		t.Fatal(err)
	}
	rb, err := w.Score(b, h, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ra.Score == rb.Score {
		return "tie"
	}
	if ra.Score > rb.Score {
		return "a"
	}
	return "b"
}

func TestSorceressPrefersFCRAndSkillsOverLife(t *testing.T) {
	h := Hero{Class: "Sorceress", Level: 30, Str: 40, Dex: 40}
	fcrRing := Item{Slot: "ring", FCR: 10, Life: 5}                   // 5*10 + .5*5
	lifeRing := Item{Slot: "ring", Life: 40, LifeLeech: 6, MinDmg: 4} // melee stats are worth 0 to a caster except life
	if got := pick(t, h, "ring", fcrRing, lifeRing); got != "a" {
		t.Fatalf("sorceress ring: %s, want FCR ring", got)
	}
	skills := Item{Slot: "amulet", ClassSkills: 2}
	res := Item{Slot: "amulet", Resist: [4]int{30, 30, 0, 0}}
	if got := pick(t, h, "amulet", skills, res); got != "a" {
		t.Fatalf("sorceress amulet: %s, want +2 class skills (350) over 30/30 resists (135)", got)
	}
}

func TestPaladinPrefersLeechIASAndDamage(t *testing.T) {
	h := Hero{Class: "Paladin", Level: 30, Str: 90, Dex: 60}
	leech := Item{Slot: "ring", LifeLeech: 6, IAS: 10, MinDmg: 2}
	fcr := Item{Slot: "ring", FCR: 10, Life: 5}
	if got := pick(t, h, "ring", leech, fcr); got != "a" {
		t.Fatalf("paladin ring: %s, want leech/IAS ring (melee start build)", got)
	}
	// Melee weapon skills bonus counts at a quarter: +1 all skills (50) loses to 30 bonus max damage (90).
	skillsAxe := Item{Slot: "weapon", AllSkills: 1}
	dmgAxe := Item{Slot: "weapon", MaxDmg: 30}
	if got := pick(t, h, "weapon", skillsAxe, dmgAxe); got != "b" {
		t.Fatalf("paladin weapon: %s, want the damage axe", got)
	}
}

func TestPaladinBuildFlagSwitchesRole(t *testing.T) {
	w := load(t)
	leech := Item{Slot: "ring", LifeLeech: 6, IAS: 10}
	fcr := Item{Slot: "ring", FCR: 10}
	hd := Hero{Class: "Paladin", Build: "sololeveling_paladin_hammerdin", Level: 30, Str: 90, Dex: 60}
	a, _ := w.Score(leech, hd, nil)
	b, _ := w.Score(fcr, hd, nil)
	if a.Score >= b.Score {
		t.Fatalf("hammerdin is a caster build in SoloLeveling: leech %v vs fcr %v", a.Score, b.Score)
	}
	sm := hd
	sm.Build = "sololeveling_paladin_smiter"
	a, _ = w.Score(leech, sm, nil)
	b, _ = w.Score(fcr, sm, nil)
	if a.Score <= b.Score {
		t.Fatalf("smiter is melee: leech %v vs fcr %v", a.Score, b.Score)
	}
}

func TestAssassinCasterOverride(t *testing.T) {
	w := load(t)
	r := w.Roles["ass/caster"]
	if r.FCR != 2 || r.IAS != 4 {
		t.Fatalf("assassin caster FCR/IAS: %v/%v, want 2/4", r.FCR, r.IAS)
	}
	if s := w.Roles["sor/caster"]; s.FCR != 5 || s.IAS != 0 {
		t.Fatalf("sorceress caster FCR/IAS: %v/%v, want 5/0", s.FCR, s.IAS)
	}
	h := Hero{Class: "Assassin", Level: 30, Str: 60, Dex: 80}
	if got := pick(t, h, "gloves", Item{Slot: "gloves", IAS: 20}, Item{Slot: "gloves", FCR: 20}); got != "a" {
		t.Fatalf("assassin gloves: %s, want IAS (4) over FCR (2)", got)
	}
}

func TestCannotBeFrozenOnlyWhenMissing(t *testing.T) {
	w := load(t)
	it := Item{Slot: "boots", CannotBeFrozen: true}
	for class, want := range map[string]float64{"Sorceress": 25, "Barbarian": 100} {
		h := Hero{Class: class}
		r, _ := w.Score(it, h, nil)
		if r.Score != want {
			t.Fatalf("%s: %v, want %v", class, r.Score, want)
		}
		h.CannotBeFrozen = true
		if r, _ = w.Score(it, h, nil); r.Score != 0 {
			t.Fatalf("%s already frozen-proof: %v, want 0", class, r.Score)
		}
	}
}

func TestEveryPlanClassResolvesAndUnknownErrors(t *testing.T) {
	w := load(t)
	for _, c := range []string{"Paladin", "Sorceress", "Necromancer", "Amazon", "Assassin", "Barbarian", "Druid"} {
		if _, err := w.Score(Item{Slot: "ring", Life: 1}, Hero{Class: c}, nil); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	for _, h := range []Hero{{Class: "Gnome"}, {Class: "Paladin", Build: "sololeveling_nope"}, {Class: "Sorceress", Build: "sololeveling_paladin_smiter"}} {
		_, err := w.Score(Item{Slot: "ring"}, h, nil)
		if err == nil {
			t.Fatalf("%+v must error", h)
		}
		t.Log(err)
	}
}
