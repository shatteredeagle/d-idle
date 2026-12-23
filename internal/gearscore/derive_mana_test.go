package gearscore

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The mana model of the tests reads the game's skill mana from ../power/skilldamage.json and the class pools from
// ../reach/charstats.json by path (V, tags of those files), so this package imports no bot-lane package.

type jsonMana struct {
	mana    map[string][]float64
	classes map[string]struct {
		StartMana    float64 `json:"startMana"`
		ManaPerLevel float64 `json:"manaPerLevel"`
		ManaPerEner  float64 `json:"manaPerEnergy"`
	}
}

var classNames = map[string]string{"sor": "sorceress", "pal": "paladin", "nec": "necromancer", "dru": "druid",
	"bar": "barbarian", "ass": "assassin", "ama": "amazon"}

func newJSONMana(t *testing.T) *jsonMana {
	t.Helper()
	m := &jsonMana{mana: map[string][]float64{}}
	var sk struct {
		Skills map[string]struct {
			Mana []float64 `json:"mana"`
		} `json:"skills"`
	}
	readJSON(t, "../power/skilldamage.json", &sk)
	for n, s := range sk.Skills {
		m.mana[n] = s.Mana
	}
	var cs struct {
		Classes map[string]struct {
			StartMana    float64 `json:"startMana"`
			ManaPerLevel float64 `json:"manaPerLevel"`
			ManaPerEner  float64 `json:"manaPerEnergy"`
		} `json:"classes"`
	}
	readJSON(t, "../reach/charstats.json", &cs)
	m.classes = cs.Classes
	return m
}

func (m *jsonMana) class(c string) (struct {
	StartMana    float64 `json:"startMana"`
	ManaPerLevel float64 `json:"manaPerLevel"`
	ManaPerEner  float64 `json:"manaPerEnergy"`
}, error) {
	c = strings.ToLower(c)
	if n, ok := classNames[c[:min(3, len(c))]]; ok {
		c = n
	}
	r, ok := m.classes[c]
	if !ok {
		return r, fmt.Errorf("no mana row for class %q", c)
	}
	return r, nil
}

func (m *jsonMana) ManaPerUse(class, skill string, level int) (float64, error) {
	row, ok := m.mana[skill]
	if !ok || len(row) == 0 {
		return 0, fmt.Errorf("no mana data for skill %q", skill)
	}
	if level < 1 || level > len(row) {
		return 0, fmt.Errorf("skill %q has no mana at level %d", skill, level)
	}
	return row[level-1], nil
}

// Pool: charstats gains are quarter points (4 = one per level or per energy point), the class start includes its base energy.
func (m *jsonMana) Pool(class string, lvl, energy int) (float64, error) {
	c, err := m.class(class)
	if err != nil {
		return 0, err
	}
	return c.StartMana + float64(lvl-1)*c.ManaPerLevel/4 + float64(energy)*c.ManaPerEner/4, nil
}

func (m *jsonMana) PerEnergy(class string) (float64, error) {
	c, err := m.class(class)
	return c.ManaPerEner / 4, err
}

// RegenPerSec: the whole pool in 120 seconds with no recovery bonus (U: the regeneration rate is not read from the
// game files yet; the corpus report shows how much the answer depends on it).
func (m *jsonMana) RegenPerSec(class string, pool float64) (float64, error) {
	if _, err := m.class(class); err != nil {
		return 0, err
	}
	return pool / 120, nil
}

// PotionMana: a regular mana potion (U: the potion tables are not read; the belt of the plans carries these).
func (m *jsonMana) PotionMana(class string) (float64, error) {
	if _, err := m.class(class); err != nil {
		return 0, err
	}
	return 120, nil
}

// manaPlanOf builds the mana plan of a shipped build from its table: the main attack of the rate plan at its points
// (at most 20, U: mid-game), the hero of the corpus (level 30), a one-minute stretch with 20 kills and one belt column of
// mana potions (all three U: the reference encounter set is not read yet).
func manaPlanOf(t *testing.T, m *jsonRates, id string) (ManaPlan, RateWeights, bool, error) {
	t.Helper()
	rp, ok := ratePlanOf(t, m, id)
	if !ok {
		return ManaPlan{}, RateWeights{}, false, nil
	}
	w := load(t)
	rw, err := w.DerivedRateWeights(m, rp)
	if err != nil {
		return ManaPlan{}, RateWeights{}, true, err
	}
	sp := planOf(t, id)
	return ManaPlan{Class: sp.Class, Build: id, Attack: rp.Attack, AttackLevel: min(sp.Points[rp.Attack], 20), CharLevel: 30,
		Rates: rw, WindowSeconds: 60, Kills: 20, ManaPotions: 4}, rw, true, nil
}

func derivedMana(t *testing.T, w *Weights) (map[string]ManaWeights, map[string]error) {
	t.Helper()
	jr, jm := newJSONRates(t), newJSONMana(t)
	ok, bad := map[string]ManaWeights{}, map[string]error{}
	for id := range w.Builds {
		if !strings.HasPrefix(id, "sololeveling_") {
			continue
		}
		p, _, has, err := manaPlanOf(t, jr, id)
		if !has {
			bad[id] = fmt.Errorf("build buys no damage skill with a rate")
			continue
		}
		if err == nil {
			var mw ManaWeights
			if mw, err = w.DerivedManaWeights(jm, p); err == nil {
				ok[id] = mw
				continue
			}
		}
		bad[id] = err
	}
	return ok, bad
}

func TestDerivedManaTwoClasses(t *testing.T) {
	w := load(t)
	d, bad := derivedMana(t, w)
	for id, e := range bad {
		t.Logf("not derivable: %s: %v", id, e)
	}
	for _, id := range []string{"sololeveling_sorceress_cold", "sololeveling_paladin_smiter", "sololeveling_paladin_hammerdin"} {
		mw, ok := d[id]
		if !ok {
			t.Fatalf("%s not derived: %v", id, bad[id])
		}
		t.Logf("%-32s %-15s per use %5.1f every %.2fs demand %6.0f supply %6.0f pool %5.0f  +40 mana %.1f  +10%% recovery %.1f  +5/kill %.1f  column %.1f",
			id, mw.Attack, mw.PerUse, mw.Seconds, mw.Demand, mw.Supply, mw.Pool, mw.Value(Item{Mana: 40}), mw.Value(Item{ManaRegen: 10}),
			mw.Value(Item{ManaAfterKill: 5}), mw.ColumnValue())
	}
	sor, pal := d["sololeveling_sorceress_cold"], d["sololeveling_paladin_smiter"]
	// mana hungry against not: the caster pays more mana per second of attack
	if sor.PerUse/sor.Seconds <= pal.PerUse/pal.Seconds {
		t.Errorf("sorceress %.2f mana/s not above paladin %.2f", sor.PerUse/sor.Seconds, pal.PerUse/pal.Seconds)
	}
	if !sor.Binding() {
		t.Errorf("sorceress cold should be mana bound over a minute: demand %v supply %v", sor.Demand, sor.Supply)
	}
	if pal.Binding() {
		t.Errorf("paladin smiter (2 mana a swing) should not be mana bound: demand %v supply %v", pal.Demand, pal.Supply)
	}
	if v := pal.Value(Item{Mana: 40, ManaRegen: 20, ManaAfterKill: 5, Energy: 10}); v != 0 {
		t.Errorf("a build whose attack is sustained values mana at %v, want 0 (not binding)", v)
	}
	// worth of a bound build rises with mana, saturates at the demand, and is linear before it
	if a, b := sor.Value(Item{Mana: 20}), sor.Value(Item{Mana: 40}); !(a > 0 && b > a && b <= 2*a+1e-9) {
		t.Errorf("sorceress +20 mana %v, +40 mana %v: want positive, rising, not above double", a, b)
	}
	if v, cap := sor.Value(Item{Mana: 1e6}), ManaUnit*(1-sor.Supply/sor.Demand); v < cap-1e-6 || v > cap+1e-6 {
		t.Errorf("worth of unlimited mana %v, want the unmet share of the window %v", v, cap)
	}
	if neg := sor.Value(Item{Mana: -40}); neg >= 0 {
		t.Errorf("losing mana is worth %v, want negative", neg)
	}
	// the other terms: energy at the class rate, recovery over the window, mana after kill times kills
	if e, m := sor.Value(Item{Energy: 10}), sor.Value(Item{Mana: int(10 * sor.PerEnergy)}); e < m-1e-6 || e > m+1e-6 {
		t.Errorf("10 energy %v, want %v (the class gives %v per point)", e, m, sor.PerEnergy)
	}
	if sor.Value(Item{ManaRegen: 10}) <= 0 || sor.Value(Item{ManaAfterKill: 5}) <= 0 || sor.Value(Item{ManaPerLevel: 2048}) <= sor.Value(Item{Mana: 29}) {
		t.Errorf("recovery, mana after kill or per level worth nothing on a bound build")
	}
	if sor.ColumnValue() <= 0 || pal.ColumnValue() != 0 {
		t.Errorf("belt column worth: sorceress %v paladin %v", sor.ColumnValue(), pal.ColumnValue())
	}
}

func TestDerivedManaErrors(t *testing.T) {
	w, jm, jr := load(t), newJSONMana(t), newJSONRates(t)
	good, _, _, err := manaPlanOf(t, jr, "sololeveling_sorceress_cold")
	if err != nil {
		t.Fatal(err)
	}
	with := func(f func(p *ManaPlan)) ManaPlan { p := good; f(&p); return p }
	cases := []struct {
		name string
		plan ManaPlan
		want string
	}{
		{"class", with(func(p *ManaPlan) { p.Class = "gnome" }), "gnome"},
		{"build", with(func(p *ManaPlan) { p.Build = "sololeveling_nope" }), "sololeveling_nope"},
		{"other class build", with(func(p *ManaPlan) { p.Class = "pal" }), "sololeveling_sorceress_cold"},
		{"no attack", with(func(p *ManaPlan) { p.Attack = "" }), "no main attack"},
		{"skill", with(func(p *ManaPlan) { p.Attack, p.Rates.Attack = "Gnome Blast", "Gnome Blast" }), "Gnome Blast"},
		{"level", with(func(p *ManaPlan) { p.AttackLevel = 99 }), "level 99"},
		{"rates of another attack", with(func(p *ManaPlan) { p.Rates.Attack = "Smite" }), "Smite"},
		{"window", with(func(p *ManaPlan) { p.WindowSeconds = 0 }), "window"},
	}
	for _, c := range cases {
		if _, err := w.DerivedManaWeights(jm, c.plan); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error naming %q, got %v", c.name, c.want, err)
		}
	}
	// a model that cannot place the class names it
	if _, err := jm.Pool("gnome", 30, 0); err == nil {
		t.Error("unknown class pool must error")
	}
}

// TestScoreWithManaLeavesDefaultAlone: the default path is untouched and the derived path changes only the mana terms.
func TestScoreWithManaLeavesDefaultAlone(t *testing.T) {
	w := load(t)
	d, _ := derivedMana(t, w)
	mw := d["sololeveling_sorceress_cold"]
	h := Hero{Class: "sor", Build: "sololeveling_sorceress_cold", Level: 30, Str: 60, Dex: 60}
	it := Item{Slot: "ring", Mana: 30, ManaRegen: 10, Life: 10, Energy: 20, ManaAfterKill: 3}
	before, _ := w.Score(it, h, nil)
	if want := 0.5*10 + 0.5*30 + 2.2*10; before.Score != want {
		t.Fatalf("default Score changed: %v want %v", before.Score, want)
	}
	got, err := w.ScoreWithMana(it, h, nil, mw)
	if err != nil {
		t.Fatal(err)
	}
	if want := 0.5*10 + mw.Value(it); got.Score != want {
		t.Errorf("derived ring %v, want life %v + mana %v", got.Score, 0.5*10, mw.Value(it))
	}
	if _, err := w.ScoreWithMana(Item{Slot: "nope"}, h, nil, mw); err == nil {
		t.Error("unknown slot must still error")
	}
}

// TestDerivedManaAgreement is the corpus report of the derived mana terms against the SoloLeveling labels.
func TestDerivedManaAgreement(t *testing.T) {
	w, c := load(t), corpus(t)
	d, bad := derivedMana(t, w)
	sub := &Weights{Classes: w.Classes, Roles: w.Roles, Builds: map[string]buildRow{}}
	for id := range d {
		sub.Builds[id] = w.Builds[id]
	}
	var ids []string
	for id := range bad {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		t.Logf("not derivable, excluded from the report: %s: %v", id, bad[id])
	}
	rs, err := c.Agreement(sub, func(p Pair) (float64, float64, error) {
		mw := d[p.Hero.Build]
		ra, err := w.ScoreWithMana(p.RawA, p.Hero, p.Replaced, mw)
		if err != nil {
			return 0, 0, err
		}
		rb, err := w.ScoreWithMana(p.RawB, p.Hero, p.Replaced, mw)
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

// TestManaUnitAnchor: ManaUnit keeps the median worth of +40 max mana on the builds of the test classes at
// SoloLeveling's 0.5 per point (20), within 5 percent.
func TestManaUnitAnchor(t *testing.T) {
	w := load(t)
	d, _ := derivedMana(t, w)
	var v []float64
	for id, mw := range d {
		if bl := w.Builds[id]; bl.Class == "sor" || bl.Class == "pal" {
			v = append(v, mw.Value(Item{Mana: 40}))
		}
	}
	if len(v) == 0 {
		t.Fatal("no build derived")
	}
	sort.Float64s(v)
	med := v[len(v)/2]
	t.Logf("median %.2f over %d builds: %v", med, len(v), v)
	if med < 19 || med > 21 {
		t.Errorf("median worth of +40 mana %.2f, want 20 +-5%%: recompute ManaUnit = %.0f", med, ManaUnit*20/med)
	}
}
