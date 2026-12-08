package bot

import (
	"sync"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/modevars"
	"d2lod-bot/internal/resource"
)

func TestResolveMode(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, tc := range []struct {
			name      string
			cfgHC     bool
			known, hc bool
			want      Mode
			source    string
			mismatch  bool
		}{
			{"game softcore", false, true, false, Softcore, "game", false},
			{"game hardcore", false, true, true, Hardcore, "game", false},
			{"no bit, default", false, false, false, Softcore, "default", false},
			{"no bit, config override", true, false, false, Hardcore, "config", false},
			{"config override agrees", true, true, true, Hardcore, "config", false},
			{"config override beats game", true, true, false, Hardcore, "config", true},
		} {
			p := &d2.Player{Class: class, Name: "x", Hardcore: tc.hc, HardcoreKnown: tc.known}
			got := ResolveMode(Config{Hardcore: tc.cfgHC}, p)
			if got.Mode != tc.want || got.Source != tc.source || got.Mismatch != tc.mismatch {
				t.Errorf("%v %s: %+v", class, tc.name, got)
			}
		}
	}
	if got := ResolveMode(Config{}, nil); got.Mode != Softcore {
		t.Errorf("nil player: %+v", got)
	}
}

func TestBuildTuningForSameInBothModes(t *testing.T) {
	c := Config{}
	a, _, err := c.BuildTuningFor(Softcore)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := c.BuildTuningFor(Hardcore)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("no mode rows exist yet: tunings must be identical")
	}
	if _, _, err := c.BuildTuningFor("nightmare"); err == nil {
		t.Error("unknown mode must error")
	}
}

var regOnceModevars sync.Once

func TestBuildTuningWithOverlayOrder(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resource.Knobs) })
	ov, err := modevars.Load("../../data/modevars/hardcore.json", "hardcore", []string{"sorceress", "barbarian"})
	if err != nil {
		t.Fatal(err)
	}
	soft, _, _ := Config{}.BuildTuningFor(Softcore)
	for _, class := range []string{"sorceress", "barbarian"} {
		hc, _, err := Config{}.BuildTuningWith(Hardcore, ov, class)
		if err != nil {
			t.Fatal(err)
		}
		if hc.Combat.ChickenPct <= soft.Combat.ChickenPct {
			t.Errorf("%s: overlay not applied (%d vs %d)", class, hc.Combat.ChickenPct, soft.Combat.ChickenPct)
		}
		// explicit overrides win over the overlay
		hc2, _, err := Config{Tuning: map[string]float64{"combat.chickenPct": 20}}.BuildTuningWith(Hardcore, ov, class)
		if err != nil || hc2.Combat.ChickenPct != 20 {
			t.Errorf("%s: override must win: %v %d", class, err, hc2.Combat.ChickenPct)
		}
	}
	if _, _, err := (Config{}).BuildTuningWith(Softcore, ov, ""); err == nil {
		t.Error("hardcore overlay with softcore mode must error")
	}
}
