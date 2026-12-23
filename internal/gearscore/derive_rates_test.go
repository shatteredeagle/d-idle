package gearscore

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The rate model of the tests reads the game's frame data from ../power/skilldamage.json by path (V run, tags of that
// file), so this package imports no bot-lane package. Formulas as in internal/power: attack ticks = ceil(256 N /
// rate), cast ticks = ceil(256 N / rate) - 1 (no - 1 for a sequence animation), at least the skill's delay frames.

type jsonRates struct {
	frames map[string]map[string]map[string]struct{ Frames int }
	attack map[int][]int
	cast   []int
	skills map[string]struct {
		Anim        string   `json:"anim"`
		SeqTrans    string   `json:"seqtrans"`
		RateKind    string   `json:"rate_kind"`
		DelayFrames *float64 `json:"delay_frames"`
		SrcDam      *float64 `json:"srcdam"`
		Elem        map[string]rng
		Phys        map[string]rng
	}
}

func newJSONRates(t *testing.T) *jsonRates {
	t.Helper()
	var f struct {
		Rate struct {
			AttackWSM0 []int            `json:"attack_wsm0"`
			ByWSM      map[string][]int `json:"attack_by_wsm"`
			Cast       []int            `json:"cast"`
		} `json:"rate"`
		Frames map[string]map[string]map[string]struct{ Frames int } `json:"frames"`
		Skills map[string]struct {
			Anim        string   `json:"anim"`
			SeqTrans    string   `json:"seqtrans"`
			RateKind    string   `json:"rate_kind"`
			DelayFrames *float64 `json:"delay_frames"`
			SrcDam      *float64 `json:"srcdam"`
			Elem        map[string]rng
			Phys        map[string]rng
		} `json:"skills"`
	}
	readJSON(t, "../power/skilldamage.json", &f)
	m := &jsonRates{frames: f.Frames, cast: f.Rate.Cast, skills: f.Skills, attack: map[int][]int{0: f.Rate.AttackWSM0}}
	for k, v := range f.Rate.ByWSM {
		var n int
		fmt.Sscanf(k, "%d", &n)
		m.attack[n] = v
	}
	return m
}

func (m *jsonRates) Ticks(q RateQuery) (int, string, error) {
	sk, ok := m.skills[q.Skill]
	if !ok {
		return 0, "", fmt.Errorf("no skill %q in the frame data", q.Skill)
	}
	code := strings.ToLower(q.Class)
	if len(code) > 3 {
		code = code[:3]
	}
	byMode, ok := m.frames[code]
	if !ok {
		return 0, "", fmt.Errorf("no animation frames for class %q", q.Class)
	}
	mode := sk.SeqTrans
	if mode == "" {
		mode = sk.Anim
	}
	wc := q.WeaponClass
	if wc == "" {
		wc = "1HS"
	}
	fr, ok := byMode[mode][wc]
	if !ok || fr.Frames <= 0 {
		return 0, "", fmt.Errorf("no frames for class %q skill %q mode %q weapon class %q", q.Class, q.Skill, mode, wc)
	}
	var t int
	kind := RateAttack
	if sk.RateKind == "cast" {
		kind = RateCast
		t = (256*fr.Frames + m.cast[min(q.FCR, len(m.cast)-1)] - 1) / m.cast[min(q.FCR, len(m.cast)-1)]
		if sk.Anim != "SQ" {
			t--
		}
	} else {
		row, ok := m.attack[q.WSM]
		if !ok {
			return 0, "", fmt.Errorf("no attack rate row for weapon speed %d", q.WSM)
		}
		r := row[min(q.IAS, len(row)-1)]
		t = (256*fr.Frames + r - 1) / r
	}
	if sk.DelayFrames != nil {
		t = max(t, int(*sk.DelayFrames))
	}
	return t, kind, nil
}

// attackOf is the build's main attack: the damage skill with a rate and an animation that has the most points.
func (m *jsonRates) attackOf(p SkillPlan) string {
	best := ""
	names := make([]string, 0, len(p.Points))
	for n := range p.Points {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		sk, ok := m.skills[n]
		if !ok || (sk.SrcDam == nil && len(sk.Elem) == 0 && len(sk.Phys) == 0) || (sk.Anim == "" && sk.SeqTrans == "") ||
			(sk.RateKind != "cast" && sk.RateKind != "attack") {
			continue
		}
		if best == "" || p.Points[n] > p.Points[best] {
			best = n
		}
	}
	return best
}

// weaponOf is the animation weapon class a build swings (U: by the build's name, the class of weapon its guide uses).
func weaponOf(id string) string {
	switch {
	case strings.Contains(id, "javazon"), strings.Contains(id, "amazon_leveling"):
		return "2HT"
	case strings.Contains(id, "witchyzon"), strings.Contains(id, "amazon_start"):
		return "BOW"
	case strings.Contains(id, "druid_fury"), strings.Contains(id, "druid_rabies"):
		return "HTH"
	}
	return "1HS"
}

// attackOverride names the main attack where the most-points rule picks a shapeshift or a summon helper (U: from the
// build tables' own notes: Werewolf with Fury, Rabies).
var attackOverride = map[string]string{
	"sololeveling_druid_fury":   "Fury",
	"sololeveling_druid_rabies": "Rabies",
}

func ratePlanOf(t *testing.T, m *jsonRates, id string) (RatePlan, bool) {
	t.Helper()
	sp := planOf(t, id)
	a := m.attackOf(sp)
	if o, ok := attackOverride[id]; ok {
		a = o
	}
	return RatePlan{Class: sp.Class, Build: id, Attack: a, WeaponClass: weaponOf(id)}, a != ""
}

func derivedRates(t *testing.T, w *Weights, m *jsonRates) (map[string]RateWeights, map[string]error) {
	t.Helper()
	ok, bad := map[string]RateWeights{}, map[string]error{}
	for id := range w.Builds {
		if !strings.HasPrefix(id, "sololeveling_") {
			continue
		}
		rp, has := ratePlanOf(t, m, id)
		if !has {
			bad[id] = fmt.Errorf("build buys no damage skill with a rate")
			continue
		}
		rw, err := w.DerivedRateWeights(m, rp)
		if err != nil {
			bad[id] = err
			continue
		}
		ok[id] = rw
	}
	return ok, bad
}

func TestDerivedRatesTwoClasses(t *testing.T) {
	w, m := load(t), newJSONRates(t)
	d, bad := derivedRates(t, w, m)
	for id, e := range bad {
		t.Logf("not derivable: %s: %v", id, e)
	}
	sor, ok := d["sololeveling_sorceress_cold"]
	if !ok {
		t.Fatalf("sorceress cold not derived: %v", bad["sololeveling_sorceress_cold"])
	}
	pal, ok := d["sololeveling_paladin_smiter"]
	if !ok {
		t.Fatalf("paladin smiter not derived: %v", bad["sololeveling_paladin_smiter"])
	}
	if sor.Kind != RateCast || pal.Kind != RateAttack {
		t.Fatalf("kinds: sor %s pal %s, want cast and attack", sor.Kind, pal.Kind)
	}
	// the stat that does not shorten the attack is worth nothing; the one that does is a step, not a slope
	if v := sor.Value(0, 40); v != 0 {
		t.Errorf("sorceress IAS 40 worth %v, want 0 (cast attack)", v)
	}
	if v := pal.Value(40, 0); v != 0 {
		t.Errorf("paladin FCR 40 worth %v, want 0 (weapon attack)", v)
	}
	// between breakpoints a point is worth nothing: find a flat run in the table and a step after it
	flat, step := false, false
	for _, rw := range []RateWeights{sor, pal} {
		for v := 1; v < 200; v++ {
			a, b := rw.TicksAtRate[v-1], rw.TicksAtRate[v]
			if b > a {
				t.Fatalf("%s ticks rise with rate at %d", rw.Attack, v)
			}
			flat = flat || a == b
			step = step || b < a
		}
	}
	if !flat || !step {
		t.Errorf("rate table of the two builds has flat %v step %v, want both", flat, step)
	}
	// worth is monotone in the rate and the same item is worth more on a slower attack
	prev := -1.0
	for add := 0; add <= 100; add++ {
		v := sor.Value(add, 0)
		if v < prev-1e-9 {
			t.Fatalf("sorceress FCR worth falls from %v to %v at +%d", prev, v, add)
		}
		prev = v
	}
	for _, id := range []string{"sololeveling_sorceress_cold", "sololeveling_paladin_smiter", "sololeveling_paladin_hammerdin"} {
		rw := d[id]
		t.Logf("%-34s attack %-15s kind %-6s ticks %2d  +10 %.0f  +20 %.0f  +30 %.0f", id, rw.Attack, rw.Kind, rw.BaseTicks, rw.Value(10, 10), rw.Value(20, 20), rw.Value(30, 30))
	}
	// class codes and names: the weights row of the build decides, an unknown name is an error naming it
	if _, err := w.DerivedRateWeights(m, RatePlan{Class: "Sorceress", Build: "sololeveling_sorceress_cold", Attack: "Ice Blast"}); err != nil {
		t.Errorf("class name Sorceress: %v", err)
	}
}

func TestDerivedRatesErrors(t *testing.T) {
	w, m := load(t), newJSONRates(t)
	cases := []struct {
		name string
		plan RatePlan
		want string
	}{
		{"class", RatePlan{Class: "gnome", Build: "sololeveling_sorceress_cold", Attack: "Ice Blast"}, "gnome"},
		{"build", RatePlan{Class: "sor", Build: "sololeveling_nope", Attack: "Ice Blast"}, "sololeveling_nope"},
		{"other class build", RatePlan{Class: "pal", Build: "sololeveling_sorceress_cold", Attack: "Smite"}, "sololeveling_sorceress_cold"},
		{"no attack", RatePlan{Class: "sor", Build: "sololeveling_sorceress_cold"}, "no main attack"},
		{"skill", RatePlan{Class: "sor", Build: "sololeveling_sorceress_cold", Attack: "Gnome Blast"}, "Gnome Blast"},
		{"weapon class", RatePlan{Class: "pal", Build: "sololeveling_paladin_smiter", Attack: "Smite", WeaponClass: "HAM"}, "HAM"},
		{"weapon speed", RatePlan{Class: "pal", Build: "sololeveling_paladin_smiter", Attack: "Smite", WSM: 999}, "999"},
	}
	for _, c := range cases {
		if _, err := w.DerivedRateWeights(m, c.plan); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error naming %q, got %v", c.name, c.want, err)
		}
	}
}

// TestScoreWithRatesLeavesDefaultAlone: the default path is untouched, and the derived path changes only the rate terms.
func TestScoreWithRatesLeavesDefaultAlone(t *testing.T) {
	w, m := load(t), newJSONRates(t)
	d, _ := derivedRates(t, w, m)
	rw := d["sololeveling_sorceress_cold"]
	h := Hero{Class: "sor", Build: "sololeveling_sorceress_cold", Level: 30, Str: 60, Dex: 60}
	it := Item{Slot: "ring", FCR: 20, Life: 10, IAS: 10}
	before, _ := w.Score(it, h, nil)
	if before.Score != 5*20+0.5*10 {
		t.Fatalf("default Score changed: %v", before.Score)
	}
	again, _ := w.Score(it, h, nil)
	if again.Score != before.Score {
		t.Fatal("default Score not stable")
	}
	got, err := w.ScoreWithRates(it, h, nil, rw)
	if err != nil {
		t.Fatal(err)
	}
	if want := 0.5*10 + rw.Value(20, 10); got.Score != want {
		t.Errorf("derived ring %v, want life %v + rate %v", got.Score, 0.5*10, rw.Value(20, 10))
	}
	both, err := w.ScoreDerived(it, h, nil, nil, &rw)
	if err != nil || both.Score != got.Score {
		t.Errorf("ScoreDerived rates only %v %v, want %v", both.Score, err, got.Score)
	}
}

// TestDerivedRatesAgreement is the corpus report of the derived rate terms against the SoloLeveling labels.
func TestDerivedRatesAgreement(t *testing.T) {
	w, m, c := load(t), newJSONRates(t), corpus(t)
	d, bad := derivedRates(t, w, m)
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
		rw := d[p.Hero.Build]
		ra, err := w.ScoreWithRates(p.RawA, p.Hero, p.Replaced, rw)
		if err != nil {
			return 0, 0, err
		}
		rb, err := w.ScoreWithRates(p.RawB, p.Hero, p.Replaced, rw)
		return ra.Score, rb.Score, err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + formatReport(rs))
	for _, r := range rs {
		for _, x := range r.Disagreements {
			t.Logf("disagree [%s] %s", r.Build, x)
		}
	}
}

// TestRateUnitAnchor: RateUnit keeps the median worth of +20 FCR from nothing on the cast builds of the test classes at
// SoloLeveling's 5 per point (100), within 5 percent.
func TestRateUnitAnchor(t *testing.T) {
	w, m := load(t), newJSONRates(t)
	d, _ := derivedRates(t, w, m)
	var v []float64
	for id, rw := range d {
		if bl := w.Builds[id]; rw.Kind == RateCast && (bl.Class == "sor" || bl.Class == "pal") {
			v = append(v, rw.Value(20, 0))
		}
	}
	if len(v) == 0 {
		t.Fatal("no cast build derived")
	}
	sort.Float64s(v)
	med := v[len(v)/2]
	if med < 95 || med > 105 {
		t.Errorf("median worth of +20 FCR %.1f, want 100 +-5%%: recompute RateUnit = %.0f", med, RateUnit*100/med)
	}
}
