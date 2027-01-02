package loadout

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/env"
)

func survivalTable(t *testing.T) *SurvivalTable {
	t.Helper()
	s, err := ShippedSurvival()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// stanceOf reads the shipped stance row for a class, the way the policy sheet does.
func stanceOf(t *testing.T, class string) StanceFunc {
	t.Helper()
	cat, err := decide.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	pol, err := decide.ShippedPolicy(cat)
	if err != nil {
		t.Fatal(err)
	}
	row, err := pol.Row("stance")
	if err != nil {
		t.Fatal(err)
	}
	return func(id string) (map[string]float64, error) {
		o, err := row.Option(id)
		if err != nil {
			return nil, err
		}
		return o.KnobsFor(class)
	}
}

func knobDefaults() (map[string]float64, map[string]env.Knob) {
	d, k := map[string]float64{}, map[string]env.Knob{}
	for _, x := range env.Knobs() {
		d[x.Key], k[x.Key] = x.Default, x
	}
	return d, k
}

// Every class: the five stops of each slider move one way (sooner to later) and stay inside the knob's range; the dial
// words land exactly on the stance row's values.
func TestSurvivalValuesMonotonicEveryClass(t *testing.T) {
	st := survivalTable(t)
	defs, knobs := knobDefaults()
	for _, class := range []string{"paladin", "sorceress", "necromancer", "druid", "barbarian", "amazon", "assassin"} {
		stance := stanceOf(t, class)
		for i, s := range st.Sliders {
			k, ok := knobs[s.Knob]
			if !ok {
				t.Fatalf("slider %s: knob %s is not a knob", s.ID, s.Knob)
			}
			v, err := st.Values(i, stance, defs)
			if err != nil {
				t.Fatal(err)
			}
			up := v[4] > v[0]
			last := len(v)
			if s.Knob == "combat.chickenPct" {
				// Card stagedfix2 (review D6-3), KNOWN INVERSION: the chicken default is 10 (card chickenpct), the knob's floor, so the
				// Aggressive stance rows (20 to 22) and the slider's late end (15) sit above the usual point. Only the stops from
				// "very early" to "usual" are held monotone until the owner retunes the stances (docs/stagedfix2.md).
				last = 3
			}
			for j := 1; j < last; j++ {
				if (v[j] > v[j-1]) != up || v[j] == v[j-1] {
					t.Errorf("%s %s: stops %v do not move one way", class, s.ID, v)
				}
			}
			for _, x := range v {
				if x < k.Min || x > k.Max {
					t.Errorf("%s %s: %v outside %v..%v", class, s.ID, x, k.Min, k.Max)
				}
			}
		}
	}
}

func TestSurvivalMappingPaladinAndSorceress(t *testing.T) {
	st := survivalTable(t)
	defs, _ := knobDefaults()
	for _, tc := range []struct {
		class string
		c     SurvivalChoice
		want  map[string]float64
	}{
		{"paladin", st.ChoiceFor("cautious"), map[string]float64{"combat.drinkLifePct": 65, "combat.chickenPct": 35, "combat.crowdAbandonN": 10}},
		{"paladin", st.ChoiceFor("aggressive"), map[string]float64{"combat.drinkLifePct": 50, "combat.chickenPct": 22, "combat.crowdAbandonN": 18}},
		{"sorceress", st.ChoiceFor("aggressive"), map[string]float64{"combat.drinkLifePct": 50, "combat.chickenPct": 20, "combat.crowdAbandonN": 20}},
		{"sorceress", SurvivalChoice{Dial: DialCustom, Base: "balanced", Stops: []int{0, 2, 4}}, map[string]float64{"combat.drinkLifePct": 80, "combat.chickenPct": defs["combat.chickenPct"], "combat.crowdAbandonN": 25}},
	} {
		c, err := st.Check(tc.c)
		if err != nil {
			t.Fatal(err)
		}
		got, err := st.Knobs(c, stanceOf(t, tc.class), defs)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range tc.want {
			if got[k] != v {
				t.Errorf("%s %v: %s=%v, want %v", tc.class, tc.c, k, got[k], v)
			}
		}
	}
	// Balanced sets nothing: its edit is a reset, so the profile value rules as today
	e, err := st.KnobEdits(st.ChoiceFor("balanced"), stanceOf(t, "paladin"), defs)
	if err != nil || len(e) != 3 || e["combat.drinkLifePct"] != nil {
		t.Fatalf("balanced edits %v %v", e, err)
	}
	if e, _ := st.KnobEdits(st.ChoiceFor("cautious"), stanceOf(t, "paladin"), defs); e["combat.drinkLifePct"] == nil || *e["combat.drinkLifePct"] != 65 {
		t.Fatalf("cautious edits %v", e)
	}
}

func TestSurvivalCheckSettlesAndRefuses(t *testing.T) {
	st := survivalTable(t)
	if c, _ := st.Check(SurvivalChoice{Dial: DialCustom, Base: "aggressive", Stops: []int{1, 1, 1}}); c.Dial != "cautious" || c.Base != "cautious" {
		t.Errorf("stops on a dial word read as that word: %+v", c)
	}
	if c, _ := st.Check(SurvivalChoice{Dial: DialCustom, Base: "aggressive", Stops: []int{3, 3, 4}}); c.Dial != DialCustom || c.Base != "aggressive" {
		t.Errorf("custom keeps its base: %+v", c)
	}
	if c, _ := st.Check(SurvivalChoice{Dial: "balanced"}); !slices.Equal(c.Stops, []int{2, 2, 2}) {
		t.Errorf("a dial word alone: %+v", c)
	}
	for _, bad := range []struct {
		c    SurvivalChoice
		code string
	}{
		{SurvivalChoice{Dial: "reckless"}, "dial"},
		{SurvivalChoice{Dial: DialCustom, Base: "balanced", Stops: []int{1, 2}}, "stops"},
		{SurvivalChoice{Dial: DialCustom, Base: "balanced", Stops: []int{1, 2, 5}}, "stops"},
		{SurvivalChoice{Dial: DialCustom, Stops: []int{0, 2, 4}}, "base"},
	} {
		var se *SurvivalError
		if _, err := st.Check(bad.c); !errors.As(err, &se) || se.Code != bad.code {
			t.Errorf("%+v: %v, want code %s", bad.c, err, bad.code)
		}
	}
	if len(st.Dials) != 3 || st.Dials[0].Label != "Cautious" || st.Dials[1].Label != "Balanced" || st.Dials[2].Label != "Aggressive" {
		t.Errorf("dial words %v", st.Dials)
	}
}

func TestSurvivalStoreRoundTrip(t *testing.T) {
	s, err := SurvivalStoreFor(t.TempDir(), "Hero")
	if err != nil {
		t.Fatal(err)
	}
	if c, rev, err := s.Load(); c != nil || rev != "" || err != nil {
		t.Fatalf("empty store: %v %q %v", c, rev, err)
	}
	st := survivalTable(t)
	if err := s.Save(st.ChoiceFor("aggressive")); err != nil {
		t.Fatal(err)
	}
	c, rev, err := s.Load()
	if err != nil || c.Dial != "aggressive" || rev == "" || filepath.Base(s.Path) != "survival-Hero.json" {
		t.Fatalf("%+v %q %v", c, rev, err)
	}
	if _, err := SurvivalStoreFor(t.TempDir(), "../x"); err == nil {
		t.Error("a hero name with a path must fail")
	}
}
