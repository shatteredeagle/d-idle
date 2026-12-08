package scenario

import (
	"strings"
	"testing"
)

func okBool(b bool) *bool { return &b }

func cleanBasis() *RunBasis {
	return &RunBasis{GearDecisions: true, GearScore: true, SeedRegistered: true, TreeClean: true, OnMain: true}
}

func cleanState() *State { return &State{Version: StateVersion, Source: "d2d"} }

func labelOf(t *testing.T, r Result) string {
	t.Helper()
	l, _ := RunLabelOf(r)
	return l
}

// Declared-kit arena run: Verified, for two classes.
func TestRunLabelVerifiedKit(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		r := Result{Run: Run{ID: "arena", Class: class, Seed: 2600}, Status: Green, State: cleanState(), Basis: cleanBasis(),
			Tags: []string{SetupEquipped, GearTierTagPrefix + class + "/T18"}, WornStartOK: okBool(true)}
		if got := labelOf(t, r); got != RunVerified {
			t.Errorf("%s kit run: %s", class, got)
		}
		// a kit run is Verified whatever the equip policy was
		r.Basis.GearScore = false
		if got := labelOf(t, r); got != RunVerified {
			t.Errorf("%s kit run without gear score: %s", class, got)
		}
		r.WornStartOK = nil
		if got := labelOf(t, r); got != RunUnverified {
			t.Errorf("%s kit not confirmed worn: %s", class, got)
		}
	}
}

// Fresh run with gear decisions and gear score on: Earned; without either, not.
func TestRunLabelEarned(t *testing.T) {
	for _, class := range []string{"Sorceress", "Amazon"} {
		r := Result{Run: Run{ID: "fresh", Class: class, Seed: 1100}, Status: Red, State: cleanState(), Basis: cleanBasis(), Tags: []string{SetupEarned}}
		if got := labelOf(t, r); got != RunEarned {
			t.Errorf("%s fresh run: %s", class, got)
		}
		r.Basis.GearScore = false
		if got, why := RunLabelOf(r); got != RunUnverified || !strings.Contains(why, KnobGearScore) {
			t.Errorf("%s without gear score: %s %q", class, got, why)
		}
		r.Basis.GearScore, r.Basis.GearDecisions = true, false
		if got := labelOf(t, r); got != RunUnverified {
			t.Errorf("%s without gear decisions: %s", class, got)
		}
		r.Basis.GearDecisions = true
		r.Tags = []string{SetupEarned, GearTierTagPrefix + "x/T1"}
		if got := labelOf(t, r); got != RunUnverified {
			t.Errorf("%s earned with a gear verb: %s", class, got)
		}
	}
}

func TestRunLabelUnverified(t *testing.T) {
	base := func() Result {
		return Result{Run: Run{ID: "x", Class: "Sorceress", Seed: 1100}, Status: Green, State: cleanState(), Basis: cleanBasis(), Tags: []string{SetupEarned}}
	}
	cases := map[string]func(*Result){
		"cheated":      func(r *Result) { r.Tags = []string{SetupCheated} },
		"impossible":   func(r *Result) { r.Tags = []string{SetupImpossible, SetupCheated} },
		"blocked":      func(r *Result) { r.Status = Blocked },
		"void":         func(r *Result) { r.Status = Void },
		"pending":      func(r *Result) { r.Status = Pending },
		"writes":       func(r *Result) { r.State.WritesAfterStart = 2 },
		"unknown":      func(r *Result) { r.State.WritesAfterStart = -1 },
		"nostate":      func(r *Result) { r.State = nil },
		"unregistered": func(r *Result) { r.Basis.SeedRegistered = false },
		"dirty":        func(r *Result) { r.Basis.TreeClean = false },
		"dirtybin":     func(r *Result) { r.Prov = &Provenance{BotDirty: true} },
		"offmain":      func(r *Result) { r.Basis.OnMain = false },
		"oldresult":    func(r *Result) { r.Basis = nil },
	}
	if got := labelOf(t, base()); got != RunEarned {
		t.Fatalf("base: %s", got)
	}
	for name, f := range cases {
		r := base()
		f(&r)
		if got := labelOf(t, r); got != RunUnverified {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// OFFICIAL/EXPLORATORY is a separate axis: it never changes the run label, only the suffix.
func TestRunLabelOfficialAxisOrthogonal(t *testing.T) {
	r := Result{Run: Run{ID: "official.x", Class: "Paladin", Seed: 1100}, Status: Green, State: cleanState(), Basis: cleanBasis(),
		Tags: []string{SetupEquipped, GearTierTagPrefix + "Paladin/T18"}, WornStartOK: okBool(true)}
	want := map[string]string{"": "Verified", LabelOfficial: "Verified, OFFICIAL", LabelExploratory: "Verified, EXPLORATORY", LabelDryRun: "Verified, DRYRUN"}
	for axis, w := range want {
		r.Official = nil
		if axis != "" {
			r.Official = &OfficialRecord{Label: axis, Verdict: Green}
		}
		if got := DisplayLabel(r); got != w {
			t.Errorf("axis %q: %q want %q", axis, got, w)
		}
	}
	// the runner's own verdict wins over the status for an official row
	r.Official = &OfficialRecord{Label: LabelOfficial, Verdict: Void}
	if got := DisplayLabel(r); got != "Unverified, OFFICIAL" {
		t.Errorf("void official: %q", got)
	}
}

func TestSeedRegistered(t *testing.T) {
	reg := []byte(`{"seeds":[101],"boss_behaviour":{"seeds":[600,601]},"results":[]}`)
	for seed, want := range map[int64]bool{101: true, 600: true, 13: false, 1000: false, 1500: false, 9999: false, 602: false} {
		if got := SeedRegistered(reg, seed); got != want {
			t.Errorf("seed %d: %v", seed, got)
		}
	}
}

func TestSeedRegisteredShippedRegister(t *testing.T) {
	b := ReadHeldOut("../..")
	if len(b) == 0 {
		t.Fatal("shipped register not readable")
	}
	if !SeedRegistered(b, 101) || !SeedRegistered(b, 1100) || !SeedRegistered(b, 4000) || !SeedRegistered(b, 2600) || !SeedRegistered(b, 9701) {
		t.Error("listed seeds (flat, nested per class, heldout.d) must be registered")
	}
	if SeedRegistered(b, 13) || SeedRegistered(b, 1001) || SeedRegistered(b, 12345) || SeedRegistered(nil, 101) {
		t.Error("unlisted seed or empty register must not be registered")
	}
	// OFFICIAL axis keeps its range rule.
	if SeedRegisterOf(b, 12345) != SeedHeldOut {
		t.Error("range rule of the official axis changed")
	}
}

func TestUnlistedFourDigitSeedUnverified(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		r := Result{Run: Run{ID: "arena", Class: class, Seed: 4321}, Status: Green, State: cleanState(), Basis: cleanBasis(),
			Tags: []string{SetupEquipped, GearTierTagPrefix + class + "/T18"}, WornStartOK: okBool(true)}
		r.Basis.SeedRegistered = SeedRegistered([]byte(`{"seeds":[101]}`), r.Seed)
		l, why := RunLabelOf(r)
		if l != RunUnverified || !strings.Contains(why, "seed not registered") {
			t.Errorf("%s: %q %q", class, l, why)
		}
		r.Official = &OfficialRecord{Label: LabelOfficial, Verdict: Green}
		if OfficialAxis(r) != LabelOfficial {
			t.Errorf("%s: official axis changed", class)
		}
	}
}

func TestKnobOn(t *testing.T) {
	k := map[string]any{"a": 1.0, "b": 0.0, "c": true}
	if !KnobOn(k, "a", false) || KnobOn(k, "b", true) || !KnobOn(k, "c", false) || !KnobOn(k, "z", true) || KnobOn(k, "z", false) {
		t.Error("KnobOn")
	}
}

func TestReportAndLedgerCarryLabel(t *testing.T) {
	r := Result{Run: Run{ID: "fresh", Class: "Sorceress", Seed: 1100}, Status: Green, State: cleanState(), Basis: cleanBasis(), Tags: []string{SetupEarned}}
	var b strings.Builder
	Report(&b, []Result{r})
	if !strings.Contains(b.String(), "LABEL") || !strings.Contains(b.String(), "Earned") {
		t.Errorf("report:\n%s", b.String())
	}
}
