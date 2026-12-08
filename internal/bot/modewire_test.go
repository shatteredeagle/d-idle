package bot

import (
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/modevars"
	"d2lod-bot/internal/resource"
)

const twoClassOverlay = `{"mode":"hardcore","knobs":{"combat.chickenPct":{"value":45,"tag":"S","source":"x UNVERIFIED"}},
"classes":{"sorceress":{"combat.chickenHellPct":{"value":48,"tag":"S","source":"y UNVERIFIED"}},
"barbarian":{"combat.chickenHellPct":{"value":35,"tag":"S","source":"z UNVERIFIED"}}}}`

func TestStartOverlay(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resourceKnobs()) })
	mi, ov, err := StartOverlay(Config{})
	if err != nil || ov != nil || mi.Mode != Softcore {
		t.Fatalf("softcore: %v %v %v", mi, ov, err)
	}
	mi, ov, err = StartOverlay(Config{Hardcore: true})
	if err != nil || ov == nil || mi.Mode != Hardcore {
		t.Fatalf("hardcore: %v %v %v", mi, ov, err)
	}
	line := ModeLine(mi, ov, "")
	if !strings.Contains(line, "mode hardcore (config)") || !strings.Contains(line, "combat.chickenPct=45") {
		t.Errorf("line %q", line)
	}
	if got := ModeLine(ModeInfo{Mode: Softcore, Source: "default"}, nil, ""); !strings.Contains(got, "no overlay") {
		t.Errorf("softcore line %q", got)
	}
}

// Knob sources in GET /knobs and Value: default, profile, overlay, override; the overlay survives an edit; two classes.
func TestTunerModeSources(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resourceKnobs()) })
	ov, err := modevars.Parse([]byte(twoClassOverlay), "hardcore", classNames())
	if err != nil {
		t.Fatal(err)
	}
	for class, wantHell := range map[string]float64{"sorceress": 48, "barbarian": 35} {
		cfg := Config{Hardcore: true, Tuning: map[string]float64{"combat.chickenPct": 30}}
		tune, _, err := cfg.BuildTuningWith(Hardcore, ov, class)
		if err != nil {
			t.Fatal(err)
		}
		tn, err := NewTuner(&tune, cfg, filepath.Join(t.TempDir(), "tuning.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := tn.SetMode(Hardcore, ov.Values(class)); err != nil {
			t.Fatal(err)
		}
		b := tn.Snapshot()
		if b.Mode != "hardcore" {
			t.Errorf("%s: mode %q", class, b.Mode)
		}
		if v := b.Values["combat.chickenHellPct"]; v != wantHell || b.Sources["combat.chickenHellPct"] != "overlay" {
			t.Errorf("%s: hell %v from %q", class, v, b.Sources["combat.chickenHellPct"])
		}
		if v := b.Values["combat.chickenPct"]; v != 30 || b.Sources["combat.chickenPct"] != "override" {
			t.Errorf("%s: chicken %v from %q (override must win)", class, v, b.Sources["combat.chickenPct"])
		}
		for k, src := range b.Sources {
			if src == "overlay" && k != "combat.chickenHellPct" {
				t.Errorf("%s: unexpected overlay source for %s", class, k)
			}
		}
		x := 49.0
		if err := tn.Edit(apiEdit("combat.chickenHellPct", &x)); err != nil {
			t.Fatal(err)
		}
		if v, src, _ := tn.Value("combat.chickenHellPct"); v != 49 || src != "dashboard" {
			t.Errorf("%s: after edit %v %q", class, v, src)
		}
		if err := tn.Edit(apiEdit("combat.chickenHellPct", nil)); err != nil {
			t.Fatal(err)
		}
		if v, src, _ := tn.Value("combat.chickenHellPct"); v != wantHell || src != "overlay" {
			t.Errorf("%s: reset must fall back to the overlay: %v %q", class, v, src)
		}
	}
	// softcore: no overlay, no overlay source
	tune, _, _ := Config{}.BuildTuningFor(Softcore)
	tn, _ := NewTuner(&tune, Config{}, "")
	if err := tn.SetMode(Softcore, nil); err != nil {
		t.Fatal(err)
	}
	for k, src := range tn.Snapshot().Sources {
		if src == "overlay" {
			t.Errorf("softcore: %s from overlay", k)
		}
	}
}

func apiEdit(key string, v *float64) api.TuneEdit {
	return api.TuneEdit{Overrides: map[string]*float64{key: v}}
}

func resourceKnobs() func() []env.Knob { return resource.Knobs }
