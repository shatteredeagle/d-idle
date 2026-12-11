package combat

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/d2"
)

// Card hcwire: the fighter reads the profile's safety rule through ForMode once told the hero is hardcore. Shipped rows
// have no modes block, so the rule is the same in both modes; a block changes only the hardcore read.
func TestFighterSafetyRuleMode(t *testing.T) {
	f := &Fighter{}
	for _, p := range []*Profile{ProfileFor(d2.Paladin, BuildBlizzard), ProfileFor(d2.Sorceress, "cold"), ProfileFor(d2.Barbarian, "frenzy")} {
		if p == nil {
			t.Fatal("missing profile")
		}
		sc := f.safetyRule(p)
		f.SetHardcore(true)
		hc := f.safetyRule(p)
		f.SetHardcore(false)
		if !reflect.DeepEqual(sc, hc) {
			t.Errorf("%s: shipped rule differs by mode", p.ProfileID())
		}
	}
	for _, base := range []*SafetyRule{nil, {CrowdN: 4, CrowdPortalPct: 45, Source: "U test"}} {
		p := &Profile{Class: "x", Safety: base}
		if base != nil {
			p.Safety = &SafetyRule{CrowdN: 4, CrowdPortalPct: 45, Source: "U test",
				Modes: &SafetyModes{Hardcore: &SafetyOverride{CrowdPortalPct: func() *int { v := 60; return &v }(), Source: "U test"}}}
		}
		f.SetHardcore(false)
		if got := f.safetyRule(p); got != p.Safety {
			t.Errorf("softcore must read the plain rule")
		}
		f.SetHardcore(true)
		got := f.safetyRule(p)
		if base == nil && got != nil || base != nil && (got == nil || got.CrowdPortalPct != 60 || got.CrowdN != 4) {
			t.Errorf("hardcore read %+v", got)
		}
	}
}
