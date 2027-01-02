package thresholds

import (
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// No shipped profile carries a modes.hardcore block today (0 rows), so the overlay layer is proved on a copy of a real
// profile with one: the overlay wins in hardcore only, both layers show in the chain, and softcore is untouched.
func TestHardcoreOverlayLayer(t *testing.T) {
	cls, build := d2.Barbarian, combat.Build("frenzy")
	pr := *combat.ProfileFor(cls, build)
	n := 6
	rule := *pr.Safety
	rule.Modes = &combat.SafetyModes{Hardcore: &combat.SafetyOverride{CrowdN: &n, Source: "U test overlay"}}
	pr.Safety = &rule
	tn := env.DefaultTuning()
	for _, hc := range []bool{false, true} {
		cs, err := survival(Hero{Class: cls, Build: build, Hardcore: hc}, &pr, tn, tn)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, c := range cs {
			if c.Key != "combat.crowdN" {
				continue
			}
			found = true
			want, layer := "4", LProfile
			if hc {
				want, layer = "6", LHardcore
			}
			if c.Value != want || c.Layer != layer || hc && !c.Multi() {
				t.Errorf("hardcore=%v crowdN cell %+v, want %s from %s", hc, c, want, layer)
			}
		}
		if !found {
			t.Fatal("no crowdN cell")
		}
	}
}
