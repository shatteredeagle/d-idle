package gearscore

import (
	"errors"
	"strings"
	"testing"
)

type errMargin struct{ err error }

func (f errMargin) ItemMargin(h Hero, it Item, worn *Item) (float64, error) { return 0, f.err }

func combinedPlan(t *testing.T, jr *jsonRates, id string) (DerivedPlan, bool) {
	t.Helper()
	rp, ok := ratePlanOf(t, jr, id)
	if !ok {
		return DerivedPlan{}, false
	}
	sp := planOf(t, id)
	return DerivedPlan{Skill: sp, Rate: rp, Mana: ManaPlan{Class: sp.Class, Build: id, Attack: rp.Attack,
		AttackLevel: min(sp.Points[rp.Attack], 20), CharLevel: 30, WindowSeconds: 60, Kills: 20, ManaPotions: 4}}, true
}

func combinedModels() func(t *testing.T) DerivedModels {
	return func(t *testing.T) DerivedModels {
		return DerivedModels{Skills: newJSONModel(t), Rates: newJSONRates(t), Mana: newJSONMana(t)}
	}
}

func TestDerivedCombinesTwoClasses(t *testing.T) {
	w := load(t)
	m := combinedModels()(t)
	jr := m.Rates.(*jsonRates)
	n := map[string]int{}
	for _, id := range testBuilds(w) {
		plan, ok := combinedPlan(t, jr, id)
		if !ok {
			continue
		}
		d, err := w.NewDerived(m, plan, nil, false)
		if err != nil {
			t.Logf("%s not derivable: %v", id, err)
			continue
		}
		n[w.Builds[id].Class]++
		h := Hero{Class: plan.Skill.Class, Build: id, Level: 30, Str: 100, Dex: 100}
		it := Item{Slot: "ring", FCR: 10, Mana: 30, ManaAfterKill: 2, AllSkills: 1, Life: 40}
		got, err := d.Score(it, h, nil)
		if err != nil {
			t.Fatal(err)
		}
		// the combined score is the three derived replacements together
		want, err := w.score(it, h, nil, &d.Skills, &d.Rates, &d.Mana, nil)
		if err != nil || got.Score != want.Score {
			t.Fatalf("%s: combined %v want %v (%v)", id, got.Score, want.Score, err)
		}
		// with a provider the defence terms are the margin worth
		dm, err := w.NewDerived(m, plan, newFakeMargin(), true)
		if err != nil {
			t.Fatal(err)
		}
		gm, err := dm.Score(it, h, nil)
		wantM, err2 := w.score(it, h, nil, &dm.Skills, &dm.Rates, &dm.Mana, dm.Defense)
		if err != nil || err2 != nil || gm.Score != wantM.Score || gm.Score == got.Score {
			t.Fatalf("%s: with margin %v want %v (%v %v)", id, gm.Score, wantM.Score, err, err2)
		}
	}
	if n["sor"] == 0 || n["pal"] == 0 {
		t.Fatalf("both test classes must derive, got %v", n)
	}
}

func TestDerivedErrors(t *testing.T) {
	w := load(t)
	m := combinedModels()(t)
	jr := m.Rates.(*jsonRates)
	var plan DerivedPlan
	for _, id := range testBuilds(w) {
		if p, ok := combinedPlan(t, jr, id); ok {
			if _, err := w.NewDerived(m, p, nil, false); err == nil {
				plan = p
				break
			}
		}
	}
	if plan.Skill.Build == "" {
		t.Fatal("no derivable build")
	}
	if _, err := w.NewDerived(m, plan, nil, true); !errors.Is(err, ErrNoMargin) {
		t.Fatalf("missing margin must be ErrNoMargin, got %v", err)
	}
	d, err := w.NewDerived(m, plan, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	d.RequireMargin = true
	if _, err := d.Score(Item{Slot: "ring"}, Hero{Class: plan.Skill.Class, Build: plan.Skill.Build, Level: 30}, nil); !errors.Is(err, ErrNoMargin) {
		t.Fatalf("Score without margin must be ErrNoMargin, got %v", err)
	}
	df, err := w.DerivedDefenseWeights(errMargin{err: errors.New("no pack")}, plan.Skill.Class, plan.Skill.Build, DefenseUnit)
	if err != nil {
		t.Fatal(err)
	}
	d.Defense = &df
	if _, err := d.Score(Item{Slot: "ring"}, Hero{Class: plan.Skill.Class, Build: plan.Skill.Build, Level: 30}, nil); err == nil || !strings.Contains(err.Error(), "no pack") {
		t.Fatalf("margin error must pass through, got %v", err)
	}
	bad := plan
	bad.Skill.Class = "gnome"
	if _, err := w.NewDerived(m, bad, nil, false); err == nil || !strings.Contains(err.Error(), "gnome") {
		t.Fatalf("unknown class must be named, got %v", err)
	}
	bad = plan
	bad.Skill.Build = "sololeveling_nope"
	if _, err := w.NewDerived(m, bad, nil, false); err == nil || !strings.Contains(err.Error(), "sololeveling_nope") {
		t.Fatalf("unknown build must be named, got %v", err)
	}
	if _, err := w.NewDerived(DerivedModels{}, plan, nil, false); err == nil {
		t.Fatal("missing models must error")
	}
}

func TestScoreDefaultPathUnchangedByCombine(t *testing.T) {
	w := load(t)
	it := Item{Slot: "ring", Mana: 20, FCR: 10}
	h := Hero{Class: "Sorceress", Level: 30}
	a, err := w.Score(it, h, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := w.score(it, h, nil, nil, nil, nil, nil); a.Score != b.Score {
		t.Fatal("default path moved")
	}
}

// TestDerivedCombinedAgreement is the corpus report of the combined scorer (fake margin) against the SoloLeveling
// labels, per build. The percentages go in the card result.
func TestDerivedCombinedAgreement(t *testing.T) {
	w, c := load(t), corpus(t)
	m := combinedModels()(t)
	jr := m.Rates.(*jsonRates)
	d := map[string]*Derived{}
	sub := &Weights{Classes: w.Classes, Roles: w.Roles, Builds: map[string]buildRow{}}
	for id := range w.Builds {
		if !strings.HasPrefix(id, "sololeveling_") {
			continue
		}
		plan, ok := combinedPlan(t, jr, id)
		if !ok {
			continue
		}
		dd, err := w.NewDerived(m, plan, newFakeMargin(), true)
		if err != nil {
			t.Logf("not derivable, excluded: %s: %v", id, err)
			continue
		}
		d[id], sub.Builds[id] = dd, w.Builds[id]
	}
	rs, err := c.Agreement(sub, func(p Pair) (float64, float64, error) {
		dd := d[p.Hero.Build]
		a, err := dd.Score(p.RawA, p.Hero, p.Replaced)
		if err != nil {
			return 0, 0, err
		}
		b, err := dd.Score(p.RawB, p.Hero, p.Replaced)
		return a.Score, b.Score, err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + formatReport(rs))
}
