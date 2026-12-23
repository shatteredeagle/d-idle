package leveler

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/town/sim"
)

// The stat ids the adapter reads are the ids of these itemstatcost rows (V against the installed game tables).
func TestGearStatIDsMatchTable(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	name := map[int]string{}
	for _, s := range r.Env.Data.StatCosts {
		if s != nil {
			name[s.ID] = s.Name
		}
	}
	want := map[int]string{
		stToHit: "tohit", stToBlock: "toblock", stMinDmg: "mindamage", stMaxDmg: "maxdamage", stManaRecov: "manarecovery",
		stManaRecovB: "manarecoverybonus", stDmgRedFlat: "normal_damage_reduction", stMagRedFlat: "magic_damage_reduction",
		stDmgResPct: "damageresist", stMagResPct: "magicresist", stPoisMin: "poisonmindam", stLifeLeech: "lifedrainmindam",
		stManaLeech: "manadrainmindam", stHPRegen: "hpregen", stIAS: "item_fasterattackrate", stFHR: "item_fastergethitrate",
		stFBR: "item_fasterblockrate", stSingleSkill: "item_singleskill", stDemonDmg: "item_demondamage_percent",
		stUndeadDmg: "item_undeaddamage_percent", stOpenWounds: "item_openwounds", stCrushing: "item_crushingblow",
		stDeadly: "item_deadlystrike", stCBF: "item_cannotbefrozen", stFRW: "item_fastermovevelocity",
		stFCR: "item_fastercastrate", stAllSkills: "item_allskills", stClassSkills: "item_addclassskills",
		stTabSkills: "item_addskill_tab", stMF: "item_magicbonus", stStr: "strength", stDex: "dexterity",
		142: "item_absorbfire_percent", 144: "item_absorblight_percent", 146: "item_absorbmagic_percent", 148: "item_absorbcold_percent",
		48: "firemindam", 49: "firemaxdam", 50: "lightmindam", 51: "lightmaxdam", 52: "magicmindam", 53: "magicmaxdam",
		54: "coldmindam", 55: "coldmaxdam", stHPPerLevel: "item_hp_perlevel", stMPPerLevel: "item_mana_perlevel",
		stManaAfterKill: "item_manaafterkill", d2.StatVitality: "vitality", d2.StatEnergy: "energy", stMaxLife: "maxhp", stMaxMana: "maxmana",
	}
	for id, n := range want {
		if name[id] != n {
			t.Errorf("stat %d: table says %q, adapter assumes %q", id, name[id], n)
		}
	}
}

func ringOf(t *testing.T, r *sim.Rig, st d2.Stats) Cand {
	t.Helper()
	u := r.W.NewItem("rin", 2)
	u.Item.Flags |= d2.FlagIdentified
	return Cand{Unit: u, Slots: []int{d2.BodyRRing}, st: st, Score: -1}
}

func scoreRing(t *testing.T, l *Leveler, cls d2.Class, c Cand) float64 {
	t.Helper()
	cands := []Cand{c}
	if err := l.rescoreGear(&d2.Player{Class: cls, Level: 30, Strength: 100, Dexterity: 100}, nil, cands); err != nil {
		t.Fatalf("%s: %v", cls, err)
	}
	return cands[0].Score
}

// FCR and leech are worth different amounts to a caster and a melee hero: the same ring scores differently, and the
// terms are no longer inert (a ring with them beats a bare one).
func TestGearAdapterFillsTermsTwoClasses(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	lSorc := New(r.Env, Options{Build: "sololeveling_sorceress_start"})
	lBarb := New(r.Env, Options{Build: "sololeveling_barbarian_start"})
	fcr := ringOf(t, r, d2.Stats{stFCR: 20})
	leech := ringOf(t, r, d2.Stats{stLifeLeech: 6})
	bare := ringOf(t, r, d2.Stats{})
	sorc, barb := d2.Sorceress, d2.Barbarian
	if s, b := scoreRing(t, lSorc, sorc, fcr), scoreRing(t, lBarb, barb, fcr); s <= b || b <= scoreRing(t, lBarb, barb, bare) {
		t.Errorf("FCR 20: sorceress %v barbarian %v bare %v: want sorceress > barbarian > bare", s, b, scoreRing(t, lBarb, barb, bare))
	}
	if s, b := scoreRing(t, lSorc, sorc, leech), scoreRing(t, lBarb, barb, leech); b <= s || s != scoreRing(t, lSorc, sorc, bare) {
		t.Errorf("leech 6: sorceress %v barbarian %v: want barbarian > sorceress == bare", s, b)
	}
}

// A sololeveling_* table passes its id as Hero.Build (a caster Paladin build and a melee one score the same ring
// differently); a table the weights do not list errors naming it; the scorer errors naming an unknown build id.
func TestGearAdapterBuildID(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	leech := d2.Stats{stLifeLeech: 6}
	score := func(build string) float64 {
		return scoreRing(t, New(r.Env, Options{Build: build}), d2.Paladin, ringOf(t, r, leech))
	}
	hammer, smiter, start := score("sololeveling_paladin_hammerdin"), score("sololeveling_paladin_smiter"), score("sololeveling_paladin_start")
	if hammer >= smiter {
		t.Errorf("hammerdin (caster) %v should rate leech below smiter (melee) %v", hammer, smiter)
	}
	if smiter != start {
		t.Errorf("smiter %v and the class default %v are both melee rows", smiter, start)
	}
	// a table the weights do not list: injected, since every shipped table has a row (TestEveryTableHasGearWeights)
	l := New(r.Env, Options{Build: "paladin_unlisted"})
	l.builds["paladin_unlisted"] = &Build{Name: "paladin_unlisted", Class: "paladin"}
	cands := []Cand{ringOf(t, r, leech)}
	if err := l.rescoreGear(&d2.Player{Class: d2.Paladin, Level: 30}, nil, cands); err == nil || !strings.Contains(err.Error(), "paladin_unlisted") {
		t.Errorf("a table the weights do not list: want an error naming it, got %v", err)
	}
	h := heroOf(&d2.Player{Class: d2.Paladin}, "sololeveling_nope")
	w, _ := gearscore.Default()
	if _, err := w.Score(gearscore.Item{Slot: "ring"}, h, nil); err == nil || !strings.Contains(err.Error(), "sololeveling_nope") {
		t.Errorf("unknown build: want an error naming it, got %v", err)
	}
}

// Key skills come from the table's skills: +2 to a skill the table buys counts, +2 to another does not.
func TestGearAdapterKeySkills(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	db := r.Env.Data
	l := New(r.Env, Options{Build: "sololeveling_sorceress_leveling"})
	fb, tele := db.SkillByName("Fire Bolt"), db.SkillByName("Teleport")
	if fb == nil || tele == nil {
		t.Fatal("skills missing from the tables")
	}
	bare := scoreRing(t, l, d2.Sorceress, ringOf(t, r, d2.Stats{}))
	with := scoreRing(t, l, d2.Sorceress, ringOf(t, r, d2.Stats{uint32(fb.ID)<<16 | stSingleSkill: 2}))
	other := scoreRing(t, l, d2.Sorceress, ringOf(t, r, d2.Stats{uint32(db.SkillByName("Raise Skeleton").ID)<<16 | stSingleSkill: 2}))
	if with <= bare || other != bare {
		t.Errorf("key skill: bare %v bought %v unrelated %v", bare, with, other)
	}
}

// Vitality, energy and the per-level stats reach life and mana as SoloLeveling adds them (DT:302-303): two classes,
// each with its own sololeveling_* table, rate the same ring higher by the same amount.
func TestGearAdapterLifeManaTerms(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	for _, c := range []struct {
		cls   d2.Class
		build string
	}{{d2.Sorceress, "sololeveling_sorceress_start"}, {d2.Barbarian, "sololeveling_barbarian_start"}} {
		l := New(r.Env, Options{Build: c.build})
		score := func(st d2.Stats) float64 { return scoreRing(t, l, c.cls, ringOf(t, r, st)) }
		bare := score(d2.Stats{})
		if v, e, pl := score(d2.Stats{d2.StatVitality: 10}), score(d2.Stats{d2.StatEnergy: 10}), score(d2.Stats{stHPPerLevel: 2048}); v <= bare || e <= bare || pl <= bare {
			t.Errorf("%s: vitality %v energy %v hp/level %v, bare %v: all must beat bare", c.build, v, e, pl, bare)
		}
		// hp/level 2048 at level 30 is +30 life, the same as 30 vitality; mana likewise.
		if a, b := score(d2.Stats{stHPPerLevel: 2048}), score(d2.Stats{d2.StatVitality: 30}); a != b {
			t.Errorf("%s: hp/level at level 30 %v != 30 vitality %v", c.build, a, b)
		}
		if a, b := score(d2.Stats{stMPPerLevel: 2048}), score(d2.Stats{d2.StatEnergy: 30}); a != b {
			t.Errorf("%s: mana/level at level 30 %v != 30 energy %v", c.build, a, b)
		}
	}
}
