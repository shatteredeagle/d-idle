package scenario

import (
	"strings"
	"testing"
)

// Owner decision 2026-12-08: a declared fixed gate-state profile (tier plus level, merc, quest words, waypoints, purse, belt,
// all before the start) with zero writes after the start reads "Verified from gate", below strict Verified.
func gateScenario(class string, mut func(*Pre)) Scenario {
	merc := 0
	p := Pre{Start: StartTown, Level: 18, GearTier: class + "/T18", HeroProfile: HeroBanked, GateProfile: "andariel-gate/1", Gold: 2900,
		Waypoints: []int{-1}, Quests: []QWord{{Record: 4, Word: 8209}}, Belt: []string{"hp1", "hp1", "mp1", "mp1"}, Merc: &merc, MercLevel: 18, FullLife: true}
	if mut != nil {
		mut(&p)
	}
	return Scenario{ID: "x.gate", Title: "gate profile", Tier: "nightly", Kind: KindBehaviour, Pre: p, Matrix: Matrix{Classes: []string{class}, Seeds: []int64{1}},
		Provenance: "SETUP-GATE: fixed gate profile"}
}

func gateResult(tags []string, writes int) Result {
	st := cleanState()
	st.WritesAfterStart = writes
	return Result{Run: Run{ID: "x.gate", Class: "Sorceress", Seed: 1}, Status: Green, State: st, Basis: cleanBasis(), Tags: tags, WornStartOK: okBool(true)}
}

func TestGateProfileReadsVerifiedFromGate(t *testing.T) {
	for _, c := range gearClasses {
		su, err := BuildSetup(gateScenario(c, nil), c, 5)
		if err != nil {
			t.Fatal(c, err)
		}
		if SetupTag(su.Tags) != SetupGate || GearTierOf(su.Tags) != c+"/T18" || GateProfileOf(su.Tags) != "andariel-gate/1" {
			t.Fatalf("%s: tags %v", c, su.Tags)
		}
		if got, why := RunLabelOf(gateResult(su.Tags, 0)); got != RunVerifiedFromGate || why != "" {
			t.Errorf("%s: %s %s", c, got, why)
		}
		if got, _ := RunLabelOf(gateResult(su.Tags, 1)); got != RunUnverified {
			t.Errorf("%s: write after start must stay Unverified: %s", c, got)
		}
		// never strict Verified
		if RunVerifiedFromGate == RunVerified || DisplayLabel(gateResult(su.Tags, 0)) != RunVerifiedFromGate {
			t.Errorf("%s: label must be its own tier", c)
		}
		// the ledger keeps SETUP-GATE at zero writes and demotes to CHEATED on a write after the start
		r := gateResult(su.Tags, 0)
		r.Prov = provRes().Prov
		r.State.Source = "d2d-observer-reload"
		if rec, err := NewLedgerRecord(withProv(r), ctx0); err != nil || rec.Setup != SetupGate || rec.RunLabel != RunVerifiedFromGate {
			t.Errorf("%s: ledger %+v %v", c, rec.Setup, err)
		}
		r.State.WritesAfterStart = 2
		if rec, err := NewLedgerRecord(withProv(r), ctx0); err != nil || rec.Setup != SetupCheated || rec.RunLabel != RunUnverified {
			t.Errorf("%s: post-start write: %+v %v", c, rec.Setup, err)
		}
	}
}

func withProv(r Result) Result {
	p := provRes()
	p.Tags, p.State, p.Basis, p.WornStartOK, p.Status, p.Run.Class, p.Run.Seed = r.Tags, r.State, r.Basis, r.WornStartOK, r.Status, r.Run.Class, r.Run.Seed
	return p
}

// Any write beyond the profile (items, skills, stats, hand binds, field start, difficulty) is CHEATED and Unverified; without
// a declared profile the same writes are CHEATED too (the profile is opt-in); a kit-only row stays strict Verified.
func TestGateProfileExtraWritesStayUnverified(t *testing.T) {
	extra := map[string]func(*Pre){
		"items":      func(p *Pre) { p.Items = []Item{{Code: "rin"}} },
		"skills":     func(p *Pre) { p.Skills = []SkillSet{{Skill: 36, Points: 1}} },
		"stats":      func(p *Pre) { p.Stats = []StatSet{{Stat: 0, Value: 99}} },
		"difficulty": func(p *Pre) { p.Difficulty = "hell" },
		"life_pct":   func(p *Pre) { p.LifePct = 50 },
		"ether":      func(p *Pre) { p.Ether = 5 },
		"no profile": func(p *Pre) { p.GateProfile = "" },
	}
	for _, c := range gearClasses {
		for name, mut := range extra {
			su, err := BuildSetup(gateScenario(c, mut), c, 5)
			if err != nil {
				t.Fatal(c, name, err)
			}
			if SetupTag(su.Tags) != SetupCheated {
				t.Errorf("%s %s: tag %v", c, name, su.Tags)
			}
			if got := labelOf(t, gateResult(su.Tags, 0)); got != RunUnverified {
				t.Errorf("%s %s: %s", c, name, got)
			}
		}
		// strict kit only (no profile fields at all) stays Verified, not Verified from gate
		su, err := BuildSetup(gearScenario(c, nil), c, 5)
		if err != nil || SetupTag(su.Tags) != SetupEquipped {
			t.Fatal(c, err, su.Tags)
		}
		if got := labelOf(t, gateResult(su.Tags, 0)); got != RunVerified {
			t.Errorf("%s: kit-only %s", c, got)
		}
	}
}

func TestGateProfileValidate(t *testing.T) {
	mk := func(mut func(*Pre)) Scenario {
		s := baseScenario()
		s.Pre = gateScenario("Sorceress", mut).Pre
		s.Matrix = Matrix{Classes: []string{"Sorceress"}, Seeds: []int64{1}}
		return s
	}
	if err := mk(nil).Validate(); err != nil {
		t.Errorf("a gate profile row must validate: %v", err)
	}
	s := mk(func(p *Pre) { p.Skills = []SkillSet{{Skill: 36, Points: 1}} })
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "gate_profile") {
		t.Errorf("extra field with a profile must be refused: %v", err)
	}
	s = mk(func(p *Pre) { p.GearTier = "" })
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "gear_tier") {
		t.Errorf("profile without a tier must be refused: %v", err)
	}
	// a forged tag set without the profile name or the worn confirmation is Unverified
	if got := labelOf(t, gateResult([]string{SetupGate, GearTierTagPrefix + "Sorceress/T18"}, 0)); got != RunUnverified {
		t.Errorf("no profile tag: %s", got)
	}
}
