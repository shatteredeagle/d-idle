package combat

import (
	"encoding/json"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

// Portal first (card barbsme): the Barbarian profile's crowd of 4 leaves by portal at 45 percent; chicken stays last.
// The mechanism is class-agnostic: a profile without the block (Sorceress) keeps the knobs (crowd 8, portal at 70), and
// the same block on any other profile gives the same decisions.
func TestSafetyRulePortalFirst(t *testing.T) {
	barb := ProfileFor(d2.Barbarian, "frenzy").Safety
	if barb == nil || barb.CrowdN != 4 || barb.CrowdPortalPct != 45 {
		t.Fatalf("barbarian safety rule %+v", barb)
	}
	// the Sorceress row carries only the leave-time fields (card leavetime), no crowd numbers
	if r := ProfileFor(d2.Sorceress, "cold").Safety; r != nil && (r.CrowdN != 0 || r.CrowdPortalPct != 0) {
		t.Fatal("the Sorceress profile must keep the knobs")
	}
	other := &SafetyRule{CrowdN: 4, CrowdPortalPct: 45, Source: "U test"} // a second class with the same block
	for _, c := range []struct {
		name  string
		rule  *SafetyRule
		life  int
		crowd int
		adj   int
		want  SafetyAction
	}{
		{"barbarian 5 near 44% with a full belt: drinks first (card mercchurn)", barb, 44, 5, 1, DrinkLife},
		{"barbarian 5 near 28%: below the drink-first floor, portal", barb, 28, 5, 1, TownPortal},
		{"barbarian 5 near 50%: drinks first (crowd drink line 65)", barb, 50, 5, 1, DrinkLife},
		{"barbarian 5 near 70%: fights on", barb, 70, 5, 1, SafetyNone},
		{"barbarian 3 near 44%: not a crowd", barb, 44, 3, 1, DrinkLife},
		{"barbarian 25%: chicken line still the last resort", barb, 25, 5, 1, Chicken},
		{"other class with the block, same", other, 44, 5, 1, TownPortal},
		{"no rule: 5 near is not a crowd, drink only below 55", nil, 44, 5, 1, DrinkLife},
		{"no rule: 8 near 70% portal as before", nil, 70, 8, 1, TownPortal},
	} {
		in := crowdIn(c.life, c.crowd, c.adj, func(i *SafetyInput) {
			i.Tune = c.rule.apply(i.Tune)
			if c.life <= 25 {
				i.Belt = Belt{}
			}
		})
		if got := Decide(in); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
	if got := (*SafetyRule)(nil).apply(env.DefaultCombatTuning()); got != env.DefaultCombatTuning() {
		t.Error("nil rule changed the tuning")
	}
}

func TestValidateSafety(t *testing.T) {
	if err := validateSafety(Profiles()); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		r    SafetyRule
		want string
	}{
		{SafetyRule{CrowdN: -1}, "out of range"},
		{SafetyRule{CrowdPortalPct: 95, Source: "U"}, "out of range"},
		{SafetyRule{CrowdN: 4}, "source tag"},
	} {
		err := validateSafety([]Profile{{Class: "barbarian", Build: "t", Safety: &c.r}})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: err %v, want %q", c.r, err, c.want)
		}
	}
}

// The Howl crowd side action: 4 or more hostiles within 6 and life 85 percent or less; the same gate on a second
// class's self row (an Assassin Cloak row with the gate) behaves alike.
func TestMarkCrowdGate(t *testing.T) {
	h := newHarness(t)
	howl := ProfileFor(d2.Barbarian, "frenzy").markRows()
	if len(howl) == 0 || howl[0].Name != "Howl" || howl[0].MinNear != 4 || howl[0].MaxLifePct != 85 {
		t.Fatalf("barbarian rows %+v", howl)
	}
	cloak := []MarkRule{{Name: "Cloak of Shadows", When: "any", Self: true, Radius: 6, MinNear: 4, MaxLifePct: 85, Source: "U test"}}
	for _, c := range []struct {
		name  string
		rows  []MarkRule
		skill string
	}{{"barbarian", howl[:1], "Howl"}, {"second class", cloak, "Cloak of Shadows"}} {
		known := map[string]SkillSpec{c.skill: {Name: c.skill, Key: "f6", Cost: 4}}
		near := func(n int, life int) (markChoice, bool) {
			h.f.mark = markState{}
			p := &d2.Player{X: 100, Y: 100, Life: life, MaxLife: 100, Mana: 50, MaxMana: 50}
			var hs []Target
			for i := 0; i < n; i++ {
				hs = append(hs, Target{Unit: mon(uint32(10+i), 1, 103, 100+i%2), Dist: 3, LifePct: 100})
			}
			return h.f.markChoose(p, c.rows, known, hs)
		}
		if _, ok := near(3, 60); ok {
			t.Errorf("%s: cast with 3 near", c.name)
		}
		if _, ok := near(5, 90); ok {
			t.Errorf("%s: cast at 90 percent life", c.name)
		}
		got, ok := near(5, 85)
		if !ok || got.sp.Name != c.skill || got.at != (input.Point{X: 100, Y: 100}) {
			t.Errorf("%s: 5 near at 85 percent: %+v ok=%v", c.name, got, ok)
		}
	}
}

// Per-mode rows (card bossmoderows): no block is the identity in every mode (shipped data: zero diff); a block merges
// over the rule and is validated; the same on a second class's rule.
func TestSafetyRuleForMode(t *testing.T) {
	for _, p := range Profiles() {
		if p.Safety != nil && p.Safety.Modes != nil {
			t.Errorf("profile %q: shipped safety block carries modes; hardcore values are not filled yet", p.ProfileID())
		}
		for _, m := range []string{"", "softcore", "hardcore"} {
			got, err := p.Safety.ForMode(m)
			if err != nil || got != p.Safety {
				t.Errorf("profile %q mode %q: changed or error %v", p.ProfileID(), m, err)
			}
		}
	}
	ip := func(v int) *int { return &v }
	for _, class := range []string{"barbarian", "other"} {
		r := &SafetyRule{CrowdN: 4, CrowdPortalPct: 45, Source: "U test " + class,
			Modes: &SafetyModes{Hardcore: &SafetyOverride{CrowdPortalPct: ip(60), Source: "U test only, not shipped"}}}
		hc, err := r.ForMode("hardcore")
		if err != nil || hc.CrowdPortalPct != 60 || hc.CrowdN != 4 || r.CrowdPortalPct != 45 {
			t.Errorf("%s: %+v err %v", class, hc, err)
		}
		if sc, _ := r.ForMode("softcore"); sc.CrowdPortalPct != 45 {
			t.Errorf("%s: softcore changed", class)
		}
		r.Modes.Hardcore.CrowdPortalPct = ip(95)
		if _, err := r.ForMode("hardcore"); err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Errorf("%s: bad merge accepted: %v", class, err)
		}
		r.Modes.Hardcore = &SafetyOverride{CrowdN: ip(3)}
		if _, err := r.ForMode("hardcore"); err == nil || !strings.Contains(err.Error(), "source") {
			t.Errorf("%s: no source accepted: %v", class, err)
		}
		if _, err := r.ForMode("nightmare"); err == nil || !strings.Contains(err.Error(), "nightmare") {
			t.Errorf("unknown mode: %v", err)
		}
	}
	var m SafetyModes
	if err := json.Unmarshal([]byte(`{"hardcore":{"crowdNn":3,"source":"U x"}}`), &m); err == nil || !strings.Contains(err.Error(), "crowdNn") {
		t.Errorf("unknown field: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"softcore":{"source":"U x"}}`), &m); err == nil || !strings.Contains(err.Error(), "softcore") {
		t.Errorf("unknown mode: %v", err)
	}
}
