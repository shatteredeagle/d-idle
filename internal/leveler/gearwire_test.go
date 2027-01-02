package leveler

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/town/sim"
)

func TestGearBuildsLoadAndDefault(t *testing.T) {
	for _, c := range []struct{ class, def string }{{"amazon", "amazon_bow_normal30"}, {"necromancer", "necromancer_summoner_normal30"}, {"paladin", "paladin-normal30"}, {"druid", "druid_fire_normal30"}, {"assassin", "assassin_fireblast_normal30"}, {"barbarian", "barbarian_melee_normal30"}} {
		if got := DefaultBuildName(c.class); got != c.def {
			t.Errorf("%s default %q want %q", c.class, got, c.def)
		}
		if b := mustBuild(t, c.def); b.Class != c.class || len(b.Rows) == 0 {
			t.Errorf("%s: %+v", c.def, b)
		}
	}
	for _, n := range []string{"necromancer_leveling_normal30", "amazon_javelin_normal30"} {
		mustBuild(t, n)
	}
}

func TestChooseGearKeepsQuiverAndBow(t *testing.T) {
	quiver := Cand{Unit: d2.Unit{ID: 1}, Ranged: true, Usable: true, Score: 1, Slots: nil}
	shield := cand(2, "shield", 50, true, d2.BodyLHand)
	sword := cand(3, "sword", 50, true, d2.BodyRHand)
	if sw := ChooseGearFor("", 0, map[int]Cand{d2.BodyLHand: quiver}, []Cand{shield}); len(sw) != 0 {
		t.Fatalf("shield over quiver: %v", sw)
	}
	bow := quiver
	if sw := ChooseGearFor("", 0, map[int]Cand{d2.BodyRHand: bow}, []Cand{sword}); len(sw) != 0 {
		t.Fatalf("sword over bow: %v", sw)
	}
	if sw := ChooseGearFor("", 0, map[int]Cand{}, []Cand{shield, sword}); len(sw) != 2 {
		t.Fatalf("plain fill: %v", sw)
	}
}

// ENDBUILD: every endgame table loads for its class, the default selection is untouched, and the alias maps per class.
func TestEndgameTables(t *testing.T) {
	for class, name := range endgameBuild {
		if got := ResolveBuild(EndgameAlias, class); got != name {
			t.Errorf("%s alias %q", class, got)
		}
		b := mustBuild(t, name)
		if b.Class != class || len(b.Rows) != 89 || b.Rows[0].Clvl != 2 || b.Rows[88].Clvl != 90 {
			t.Errorf("%s: class %q rows %d", name, b.Class, len(b.Rows))
		}
		for _, r := range b.Rows {
			if r.Attr[Str]+r.Attr[Dex]+r.Attr[Vit]+r.Attr[Ene] != 5 {
				t.Errorf("%s clvl %d: stat points != 5", name, r.Clvl)
			}
		}
		if DefaultBuildName(class) == name || ResolveBuild("", class) != "" {
			t.Errorf("%s: endgame must stay opt-in", class)
		}
	}
	mustBuild(t, "paladin_hammerdin_zeal_endgame90")
	if ResolveBuild("fallback", "sorceress") != "fallback" {
		t.Error("explicit names pass through")
	}
}

// Rows without skills are banked points; the unlock row spends the bank (Paladin row 18 spends 11 in the hammer table).
func TestEndgamePaladinBank(t *testing.T) {
	b := mustBuild(t, "paladin_hammerdin_endgame90")
	var at18 int
	for _, r := range b.Rows {
		if r.Clvl == 18 {
			for _, s := range r.Skills {
				if s.Skill == "Blessed Hammer" {
					at18 += s.Points // 9 banked level points plus the Den and Radament points (quest-tagged)
				}
			}
		}
		if r.Clvl > 3 && r.Clvl < 6 && len(r.Skills) != 0 {
			t.Errorf("clvl %d should bank", r.Clvl)
		}
	}
	// The cap (clvl >= reqlevel + points held, decomp71 V) lets clvl 18 take one hammer point; the bank drains later.
	if at18 != 1 {
		t.Errorf("row 18 spends %d, want 1", at18)
	}
}

// W4: how many Smite points exist at clvl 2-17 in the plain table versus the Zeal variant (documented in docs/gear.md).
func TestPaladinEarlyPoints(t *testing.T) {
	count := func(name, skill string) int {
		n := 0
		for _, r := range mustBuild(t, name).Rows {
			if r.Clvl > 17 {
				break
			}
			for _, s := range r.Skills {
				if s.Skill == skill {
					n += s.Points
				}
			}
		}
		return n
	}
	if got := count("paladin_hammerdin_endgame90", "Smite"); got != 1 {
		t.Errorf("plain table Smite points by 17 = %d, want 1", got)
	}
	v := "paladin_hammerdin_zeal_endgame90"
	// SME review 2026-11-27 (confidence medium-high): Smite adds no damage, so the variant keeps 1 point (the Charge
	// prerequisite) and puts the rest into Might; Zeal is bought from clvl 12.
	if count(v, "Smite") != 1 || count(v, "Might") < 7 || count(v, "Zeal") != 5 || count(v, "Sacrifice") != 1 {
		t.Errorf("variant smite %d might %d zeal %d sacrifice %d", count(v, "Smite"), count(v, "Might"), count(v, "Zeal"), count(v, "Sacrifice"))
	}
	first := func(skill string) int {
		for _, r := range mustBuild(t, v).Rows {
			for _, s := range r.Skills {
				if s.Skill == skill {
					return r.Clvl
				}
			}
		}
		return 0
	}
	if first("Sacrifice") != 11 || first("Zeal") != 12 || first("Charge") < 18 {
		t.Errorf("sacrifice %d zeal %d charge %d", first("Sacrifice"), first("Zeal"), first("Charge"))
	}
}

// The banked points of clvl 4-17 do not stall the planner: at clvl 5 nothing is planned, at 18 the bank goes into the hammer.
func TestEndgamePaladinPlanSpendsBank(t *testing.T) {
	b := mustBuild(t, "paladin_hammerdin_endgame90")
	have := map[string]int{}
	owned := 0
	for _, r := range b.Rows {
		if r.Clvl > 17 {
			break
		}
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
			owned += s.Points
		}
	}
	h := Have{Attr: [4]int{86, 40, 100, 15}, Start: [4]int{25, 20, 25, 15}, Skills: have, Level: 5, StatPts: 0, SkillPts: 0}
	if got := b.Plan(h, nil, nil); len(got) != 0 {
		t.Fatalf("clvl 5 nothing to spend, got %v", got)
	}
	h.Level, h.SkillPts = 18, 11
	got := b.Plan(h, nil, nil)
	n := 0
	for _, a := range got {
		if a.Kind == KindSkill && a.Skill == "Blessed Hammer" {
			n++
		}
	}
	// The planner still ignores the per-skill cap (decomp71, own card), so it spends the whole bank; the table does not.
	if n < 1 {
		t.Fatalf("clvl 18 spends %d hammer points of 11: %v", n, got)
	}
}

// SME review 2026-11-27 (confidence high): the Zeal variant buys Blessed Aim at clvl 19 and Concentration at 20, in
// that order (Concentration needs Aim), and the plain hammerdin table keeps no Concentration before clvl 20 either.
func TestPaladinZealAuraEarly(t *testing.T) {
	for _, name := range []string{"paladin_hammerdin_zeal_endgame90", "paladin_hammerdin_endgame90"} {
		aim, conc := 0, 0
		for _, r := range mustBuild(t, name).Rows {
			for _, s := range r.Skills {
				if s.Skill == "Blessed Aim" && aim == 0 {
					aim = r.Clvl
				}
				if s.Skill == "Concentration" && conc == 0 {
					conc = r.Clvl
				}
			}
		}
		if aim == 0 || conc == 0 || aim >= conc {
			t.Errorf("%s: Blessed Aim first at %d, Concentration at %d", name, aim, conc)
		}
		if name == "paladin_hammerdin_zeal_endgame90" && (aim != 19 || conc != 20) {
			t.Errorf("%s: Blessed Aim %d, Concentration %d, want 19 and 20", name, aim, conc)
		}
	}
}

// SME review 2026-11-27, confidence medium: Holy Shield comes with the clvl 26 quest point, after Charge and with
// Blessed Hammer owned (its prerequisites), in the Zeal variant; the plain hammerdin table is not changed by it.
func TestPaladinZealHolyShieldAt26(t *testing.T) {
	b := mustBuild(t, "paladin_hammerdin_zeal_endgame90")
	have := map[string]int{}
	hs := 0
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			if s.Skill == "Holy Shield" && hs == 0 {
				hs = r.Clvl
				if have["Charge"] == 0 || have["Blessed Hammer"] == 0 {
					t.Errorf("Holy Shield at %d without Charge %d / Blessed Hammer %d", r.Clvl, have["Charge"], have["Blessed Hammer"])
				}
			}
			have[s.Skill] += s.Points
		}
	}
	if hs != 26 {
		t.Errorf("Holy Shield first at clvl %d, want 26", hs)
	}
}

// The three model interfaces read real data for two classes; an unknown class or skill is an error naming it. Needs the
// installed game tables (skipped without them).
func TestLevelerModelsTwoClasses(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	m, err := newLevelerModels(r.Env.Data)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		class, skill string
		tab          int
	}{{"Sorceress", "Blizzard", 3}, {"Paladin", "Blessed Hammer", 1}} {
		if tab, err := m.Tab(c.class, c.skill); err != nil || tab != c.tab {
			t.Errorf("%s %s tab %d %v, want %d", c.class, c.skill, tab, err, c.tab)
		}
		if mp, err := m.ManaPerUse(c.class, c.skill, 10); err != nil || mp <= 0 {
			t.Errorf("%s %s mana %v %v", c.class, c.skill, mp, err)
		}
		lo, _, err := m.Ticks(gearscore.RateQuery{Class: c.class, Skill: c.skill, WSM: 0})
		if err != nil || lo < 1 {
			t.Errorf("%s %s ticks %d %v", c.class, c.skill, lo, err)
		}
		hi, kind, err := m.Ticks(gearscore.RateQuery{Class: c.class, Skill: c.skill, FCR: 200, IAS: 200})
		if err != nil || hi > lo || (kind != gearscore.RateCast && kind != gearscore.RateAttack) {
			t.Errorf("%s %s ticks at max rate %d (base %d) kind %q %v", c.class, c.skill, hi, lo, kind, err)
		}
		if p1, _ := m.Pool(c.class, 1, 0); p1 <= 0 {
			t.Errorf("%s: pool at clvl 1 %v", c.class, p1)
		}
		p30, _ := m.Pool(c.class, 30, 10)
		if pe, _ := m.PerEnergy(c.class); p30 <= 0 || pe <= 0 {
			t.Errorf("%s: pool %v per energy %v", c.class, p30, pe)
		}
		if _, err := m.RegenPerSec(c.class, 100); err != nil {
			t.Error(err)
		}
		if pm, err := m.PotionMana(c.class); err != nil || pm <= 0 {
			t.Errorf("%s potion %v %v", c.class, pm, err)
		}
	}
	if pm, _ := m.PotionMana("Sorceress"); pm != 160 { // mp3 base 80 times the class factor 2
		t.Errorf("sorceress potion %v", pm)
	}
	for _, f := range []func() error{
		func() error { _, err := m.Tab("Wizard", "Blizzard"); return err },
		func() error { _, err := m.Pool("Wizard", 5, 0); return err },
		func() error { _, err := m.PotionMana("Wizard"); return err },
		func() error { _, err := m.ManaPerUse("Wizard", "Blizzard", 3); return err },
	} {
		if err := f(); err == nil || !strings.Contains(err.Error(), "Wizard") {
			t.Errorf("unknown class: want an error naming it, got %v", err)
		}
	}
	if _, err := m.Tab("Sorceress", "No Such Skill"); err == nil || !strings.Contains(err.Error(), "No Such Skill") {
		t.Errorf("unknown skill: %v", err)
	}
	if _, err := m.Offence("Wizard", "Frozen Armor", 5, 0); err == nil || !strings.Contains(err.Error(), "Wizard") {
		t.Errorf("unknown class on Offence: %v", err)
	}
	if got, err := m.Pool("sor", 1, 0); err != nil || got <= 0 {
		t.Errorf("class code: %v %v", got, err)
	}
	if _, err := m.Offence("Sorceress", "Blizzard", 5, 0); err != nil {
		t.Error(err)
	}
	if _, err := m.Offence("Sorceress", "Frozen Armor", 5, 0); !errors.Is(err, gearscore.ErrNoDamage) {
		t.Errorf("a buff deals no damage: %v", err)
	}
}

type zeroMargin struct{}

func (zeroMargin) ItemMargin(gearscore.Hero, gearscore.Item, *gearscore.Item) (float64, error) {
	return 0, nil
}

// leveler.gearScore 2 scores by the derived path and logs one line with both scores per decision; 1 logs nothing and
// keeps the weights score; two classes.
func TestGearScoreDerivedTwoClasses(t *testing.T) {
	geartest.Need(t)
	for _, c := range []struct {
		cls   d2.Class
		build string
	}{{d2.Sorceress, "sololeveling_sorceress_start"}, {d2.Paladin, "sololeveling_paladin_hammerdin"}} {
		var logs bytes.Buffer
		r := sim.NewRig(t)
		r.Env.Log = slog.New(slog.NewTextHandler(&logs, nil))
		l := New(r.Env, Options{Build: c.build})
		p := &d2.Player{Class: c.cls, Level: 30, Strength: 100, Dexterity: 100, Energy: 40}
		fcr := ringOf(t, r, d2.Stats{stFCR: 20, stManaAfterKill: 3})
		bare := ringOf(t, r, d2.Stats{})
		score := func(mode int) []float64 {
			r.Env.Tune.Leveler.GearScore = mode
			cands := []Cand{fcr, bare}
			if err := l.rescoreGear(p, nil, cands); err != nil {
				t.Fatalf("%s mode %d: %v", c.cls, mode, err)
			}
			return []float64{cands[0].Score, cands[1].Score}
		}
		w1 := score(1)
		if strings.Contains(logs.String(), "gearscore") {
			t.Errorf("%s: mode 1 must not log the derived line", c.cls)
		}
		d2s := score(2)
		if n := strings.Count(logs.String(), "leveler: gearscore"); n != 2 {
			t.Errorf("%s: want one log line per scored candidate, got %d:\n%s", c.cls, n, logs.String())
		}
		for _, k := range []string{"weights=", "derived=", "slot=ring"} {
			if !strings.Contains(logs.String(), k) {
				t.Errorf("%s: log lacks %q", c.cls, k)
			}
		}
		if d2s[1] != 0 && d2s[1] == w1[1] {
			t.Errorf("%s: bare ring scored %v on both paths", c.cls, d2s[1])
		}
		if c.cls == d2.Sorceress && d2s[0] <= d2s[1] {
			t.Errorf("sorceress: a ring with +20 FCR (%v) must beat a bare ring (%v) on the derived path", d2s[0], d2s[1])
		}
	}
}

// A margin provider reaches the derived score (the defence terms come from it); a class the derivation cannot place is
// an error naming it.
func TestGearScoreDerivedMarginAndUnknownClass(t *testing.T) {
	geartest.Need(t)
	r := sim.NewRig(t)
	r.Env.Tune.Leveler.GearScore = 2
	l := New(r.Env, Options{Build: "sololeveling_sorceress_start"})
	w, err := gearscore.Default()
	if err != nil {
		t.Fatal(err)
	}
	p := &d2.Player{Class: d2.Sorceress, Level: 30, Strength: 100, Dexterity: 100}
	gb, err := l.buildInfo(p, w)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := l.newDerivedScorer(p, w, gb, nil, zeroMargin{})
	if err != nil {
		t.Fatal(err)
	}
	dv, err := ds.forSlot(d2.BodyRRing)
	if err != nil || dv.Defense == nil {
		t.Fatalf("margin provider not used: %v defense %v", err, dv != nil && dv.Defense != nil)
	}
	l2 := New(r.Env, Options{Build: "sololeveling_sorceress_start"})
	if err := l2.rescoreGear(&d2.Player{Class: d2.Class(99), Level: 30}, nil, []Cand{ringOf(t, r, d2.Stats{})}); err == nil {
		t.Error("unknown class: want an error")
	}
}
