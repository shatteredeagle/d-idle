package gearscore

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// The test model reads the same files the bot data comes from, by path, so this package imports no bot-lane package:
// ../power/skilldamage.json (game.exe damage tables, V decomp29), ../../data/capabilities/capabilities.json (synergy
// names) and testdata/skilltabs.json (skill pages, see its note), and the build tables of ../plandata as JSON.

const testWeaponAvg = 25.0 // U: the weapon damage of a melee skill's weapon share; only the ratio of gains matters

type jsonModel struct {
	skills map[string]struct {
		Class    string                  `json:"class"`
		SrcDam   *float64                `json:"srcdam"`
		Elem     map[string]rng          `json:"elem"`
		Phys     map[string]rng          `json:"phys"`
		Calc     map[string][][4]float64 `json:"calc"`
		CalcDesc [4]*string              `json:"calc_desc"`
		Levels   []int                   `json:"levels"`
	}
	syn  map[string][]string
	tabs map[string]map[string]int
}

type rng struct{ Min, Max []float64 }

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(path, err)
	}
}

func newJSONModel(t *testing.T) *jsonModel {
	t.Helper()
	m := &jsonModel{tabs: map[string]map[string]int{}}
	var f struct {
		Skills map[string]struct {
			Class    string                  `json:"class"`
			SrcDam   *float64                `json:"srcdam"`
			Elem     map[string]rng          `json:"elem"`
			Phys     map[string]rng          `json:"phys"`
			Calc     map[string][][4]float64 `json:"calc"`
			CalcDesc [4]*string              `json:"calc_desc"`
			Levels   []int                   `json:"levels"`
		} `json:"skills"`
	}
	readJSON(t, "../power/skilldamage.json", &f)
	m.skills = f.Skills
	var c struct {
		Skills map[string]struct {
			Synergies []string `json:"synergies"`
		} `json:"skills"`
	}
	readJSON(t, "../../data/capabilities/capabilities.json", &c)
	m.syn = map[string][]string{}
	for n, s := range c.Skills {
		m.syn[n] = s.Synergies
	}
	var raw map[string]json.RawMessage
	readJSON(t, "testdata/skilltabs.json", &raw)
	for k, v := range raw {
		if k == "note" {
			continue
		}
		mm := map[string]int{}
		if err := json.Unmarshal(v, &mm); err != nil {
			t.Fatal(err)
		}
		m.tabs[k] = mm
	}
	return m
}

func (m *jsonModel) Tab(class, skill string) (int, error) {
	if t, ok := m.tabs[class][skill]; ok {
		return t, nil
	}
	return 0, fmt.Errorf("no tab for skill %q of class %q", skill, class)
}

func (m *jsonModel) Synergies(class, skill string) ([]string, error) { return m.syn[skill], nil }

// at is the piecewise linear synergy interpolation of internal/power (none, all1, all20).
func at(none, a1, a20 []float64, lvl int, p float64) float64 {
	i := lvl - 1
	if i < 0 || i >= len(none) {
		return 0
	}
	n, a, b := none[i], a1[i], a20[i]
	switch {
	case p <= 0:
		return n
	case p <= 1:
		return n + (a-n)*p
	}
	if p > 20 {
		p = 20
	}
	return a + (b-a)*(p-1)/19
}

func avg(sets map[string]rng, lvl int, p float64) float64 {
	n, ok := sets["none"]
	if !ok {
		return 0
	}
	a, b := sets["all1"], sets["all20"]
	if a.Min == nil {
		a = n
	}
	if b.Min == nil {
		b = n
	}
	return (at(n.Min, a.Min, b.Min, lvl, p) + at(n.Max, a.Max, b.Max, lvl, p)) / 2 / 256
}

func (m *jsonModel) Offence(class, skill string, level int, p float64) (float64, error) {
	s, ok := m.skills[skill]
	if !ok {
		if _, known := m.tabs[class][skill]; known { // on a skill page but with no damage row: an aura, buff or mastery
			return 0, ErrNoDamage
		}
		return 0, fmt.Errorf("no skill %q in the damage data", skill)
	}
	if s.Class != class {
		return 0, fmt.Errorf("skill %q is class %q, not %q", skill, s.Class, class)
	}
	if len(s.Levels) > 0 && level > len(s.Levels) {
		level = len(s.Levels)
	}
	per := avg(s.Elem, level, p) + avg(s.Phys, level, p)
	if s.SrcDam != nil {
		ed := 0.0
		for i, d := range s.CalcDesc {
			if d == nil || !strings.Contains(strings.ToLower(*d), "damage %") {
				continue
			}
			col := func(set string) []float64 {
				out := make([]float64, len(s.Calc[set]))
				for j, r := range s.Calc[set] {
					out[j] = r[i]
				}
				return out
			}
			ed = at(col("none"), col("all1"), col("all20"), level, p)
			break
		}
		per += testWeaponAvg * *s.SrcDam / 128 * (100 + ed) / 100
	}
	if per <= 0 {
		return 0, ErrNoDamage
	}
	return per, nil
}

// planOf reads a plandata build table as a SkillPlan (final points per skill).
func planOf(t *testing.T, id string) SkillPlan {
	t.Helper()
	raw, err := os.ReadFile("../plandata/build-" + id + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		Class string `json:"class"`
		Rows  []struct {
			Skills []struct {
				Skill  string `json:"skill"`
				Points int    `json:"points"`
			} `json:"skills"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	p := SkillPlan{Class: b.Class, Build: id, Points: map[string]int{}}
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			p.Points[s.Skill] += max(s.Points, 1)
		}
	}
	return p
}

// testBuilds are the shipped builds of the two test classes (a caster and a melee class): every skill of their tables
// has a damage row, a synergy list and a page in the test data.
func testBuilds(w *Weights) []string {
	var ids []string
	for id, bl := range w.Builds {
		if strings.HasPrefix(id, "sololeveling_") && (bl.Class == "sor" || bl.Class == "pal") {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func derivedAll(t *testing.T, w *Weights, m SkillModel) map[string]SkillWeights {
	t.Helper()
	out := map[string]SkillWeights{}
	for _, id := range testBuilds(w) {
		sw, err := w.DerivedSkillWeights(m, planOf(t, id))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		out[id] = sw
	}
	return out
}

func TestDerivedSkillWeightsTwoBuilds(t *testing.T) {
	w, m := load(t), newJSONModel(t)
	d := derivedAll(t, w, m)
	for _, id := range testBuilds(w) {
		sw := d[id]
		t.Logf("%-36s attack %-15s lvl %2d syn %5.1f tab %d  gain all %.3f tab %.3f key %.3f  weights all %.0f class %.0f tab %.0f key %.0f",
			id, sw.Attack, sw.AttackLevel, sw.SynergyPoints, sw.TabPage, sw.GainAll, sw.GainTab, sw.GainKey, sw.All, sw.Class, sw.Tab, sw.Key)
	}
	sor, pal := d["sololeveling_sorceress_start"], d["sololeveling_paladin_hammerdin"]
	if sor.All <= 0 || pal.All <= 0 {
		t.Fatalf("a damage build must value +all skills: sor %v pal %v", sor.All, pal.All)
	}
	if pal.Attack != "Blessed Hammer" {
		t.Errorf("hammerdin main attack %q, want Blessed Hammer", pal.Attack)
	}
	// +tab skills can never beat +all skills, and one key skill never beats all of them
	for id, sw := range d {
		if sw.Tab > sw.All+1e-9 || sw.Key > sw.All+1e-9 {
			t.Errorf("%s: tab %.1f key %.1f above all %.1f", id, sw.Tab, sw.Key, sw.All)
		}
	}
	// the two builds differ: the weights come from the build, not from the class
	if sor.All == pal.All {
		t.Errorf("caster and melee build derive the same +all weight %v", sor.All)
	}
}

func TestDerivedSkillWeightsErrors(t *testing.T) {
	w, m := load(t), newJSONModel(t)
	p := planOf(t, "sololeveling_paladin_hammerdin")
	for name, tc := range map[string]struct {
		mut  func(SkillPlan) SkillPlan
		want string
	}{
		"unknown class":   {func(p SkillPlan) SkillPlan { p.Class = "gnome"; return p }, "unknown class"},
		"unknown build":   {func(p SkillPlan) SkillPlan { p.Build = "sololeveling_gnome_start"; return p }, "unknown build"},
		"other class":     {func(p SkillPlan) SkillPlan { p.Class = "sor"; return p }, "is a pal build"},
		"unknown skill":   {func(p SkillPlan) SkillPlan { p.Points = map[string]int{"Gnome Bolt": 5}; return p }, "no tab for skill \"Gnome Bolt\""},
		"no damage skill": {func(p SkillPlan) SkillPlan { p.Points = map[string]int{"Vigor": 5}; return p }, "no damage skill"},
		"no points":       {func(p SkillPlan) SkillPlan { p.Points = nil; return p }, "no skill points"},
	} {
		cp := p
		cp.Points = map[string]int{}
		for k, v := range p.Points {
			cp.Points[k] = v
		}
		_, err := w.DerivedSkillWeights(m, tc.mut(cp))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, tc.want)
		}
	}
	if _, err := m.Offence("pal", "Vigor", 5, 0); !errors.Is(err, ErrNoDamage) && err == nil {
		t.Errorf("an aura has no offence")
	}
}

// TestScoreWithSkillsLeavesDefaultAlone: the default path is unchanged and the derived one swaps only the skill terms.
func TestScoreWithSkillsLeavesDefaultAlone(t *testing.T) {
	w, m := load(t), newJSONModel(t)
	sw, err := w.DerivedSkillWeights(m, planOf(t, "sololeveling_sorceress_start"))
	if err != nil {
		t.Fatal(err)
	}
	h := Hero{Class: "Sorceress", Build: "sololeveling_sorceress_start", Level: 30, Str: 40, Dex: 40}
	plain := Item{Slot: "ring", FCR: 10, Life: 5}
	a, _ := w.Score(plain, h, nil)
	b, err := w.ScoreWithSkills(plain, h, nil, sw)
	if err != nil || a.Score != b.Score {
		t.Errorf("an item without skills must score the same on both paths: %v %v %v", a.Score, b.Score, err)
	}
	sk := Item{Slot: "amulet", AllSkills: 1}
	a, _ = w.Score(sk, h, nil)
	b, _ = w.ScoreWithSkills(sk, h, nil, sw)
	if a.Score != 200 || b.Score != sw.All {
		t.Errorf("+1 all skills: SoloLeveling %v (want 200), derived %v (want %v)", a.Score, b.Score, sw.All)
	}
}

// TestDerivedSkillAgreement is the corpus report of the derived scorer against the SoloLeveling labels.
func TestDerivedSkillAgreement(t *testing.T) {
	w, m, c := load(t), newJSONModel(t), corpus(t)
	d := derivedAll(t, w, m)
	sub := &Weights{Classes: w.Classes, Roles: w.Roles, Builds: map[string]buildRow{}}
	for _, id := range testBuilds(w) {
		sub.Builds[id] = w.Builds[id]
	}
	rs, err := c.Agreement(sub, func(p Pair) (float64, float64, error) {
		sw := d[p.Hero.Build]
		ra, err := w.ScoreWithSkills(p.RawA, p.Hero, p.Replaced, sw)
		if err != nil {
			return 0, 0, err
		}
		rb, err := w.ScoreWithSkills(p.RawB, p.Hero, p.Replaced, sw)
		return ra.Score, rb.Score, err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + formatReport(rs))
	seen := map[string]bool{}
	for _, r := range rs {
		for _, x := range r.Disagreements {
			if !seen[x] {
				seen[x] = true
				t.Logf("disagree [%s ...] %s", r.Build, x)
			}
		}
	}
}

// TestSkillUnitAnchor: SkillUnit keeps the median +all weight of the test builds at SoloLeveling's 200 (within 5 percent).
func TestSkillUnitAnchor(t *testing.T) {
	w, m := load(t), newJSONModel(t)
	var all []float64
	for _, sw := range derivedAll(t, w, m) {
		all = append(all, sw.All)
	}
	sort.Float64s(all)
	med := all[len(all)/2]
	if med < 190 || med > 210 {
		t.Errorf("median +all weight %.1f, want 200 +-5%%: recompute SkillUnit = %.0f", med, SkillUnit*200/med)
	}
}
