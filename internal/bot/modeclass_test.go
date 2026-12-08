package bot

import (
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

func classRunner(t *testing.T, cfg Config) (*Runner, *Tuner) {
	t.Helper()
	regOnceModevars.Do(func() { env.RegisterKnobs(resourceKnobs()) })
	mi, ov, err := StartOverlay(cfg)
	if err != nil {
		t.Fatal(err)
	}
	tune, _, err := cfg.BuildTuningWith(mi.Mode, ov, "")
	if err != nil {
		t.Fatal(err)
	}
	tn, err := NewTuner(&tune, cfg, filepath.Join(t.TempDir(), "tuning.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tn.SetMode(mi.Mode, ov.Values("")); err != nil {
		t.Fatal(err)
	}
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := &Runner{cfg: cfg, e: &env.Env{Log: lg}}
	r.SetModeApply(newModeApply(tn, lg, []byte(twoClassOverlay)))
	return r, tn
}

func snapOf(name string, c d2.Class, hc bool) *d2.Snapshot {
	return &d2.Snapshot{Player: &d2.Player{Name: name, Class: c, Hardcore: hc, HardcoreKnown: true}}
}

// Character load: the game's hardcore bit picks the mode (no config field) and the class rows join the shared ones.
func TestCharacterLoadAppliesClassRows(t *testing.T) {
	for c, want := range map[d2.Class]float64{d2.Sorceress: 48, d2.Barbarian: 35} {
		r, tn := classRunner(t, Config{})
		if b := tn.Snapshot(); b.Mode != "softcore" {
			t.Fatalf("start mode %q", b.Mode)
		}
		r.noteMode(snapOf("Hc", c, true))
		b := tn.Snapshot()
		if b.Mode != "hardcore" || b.Values["combat.chickenHellPct"] != want || b.Sources["combat.chickenHellPct"] != "overlay" ||
			b.Values["combat.chickenPct"] != 45 {
			t.Errorf("%s: mode %q hell %v (%s) chicken %v", c, b.Mode, b.Values["combat.chickenHellPct"], b.Sources["combat.chickenHellPct"], b.Values["combat.chickenPct"])
		}
	}
}

// A softcore character changes nothing: same values and sources as before the load.
func TestCharacterLoadSoftcoreZeroChange(t *testing.T) {
	for _, c := range []d2.Class{d2.Sorceress, d2.Barbarian} {
		r, tn := classRunner(t, Config{})
		before := tn.Snapshot()
		r.noteMode(snapOf("Sc", c, false))
		after := tn.Snapshot()
		for k, v := range before.Values {
			if after.Values[k] != v || after.Sources[k] != before.Sources[k] {
				t.Errorf("%s: %s changed %v -> %v", c, k, v, after.Values[k])
			}
		}
		if after.Mode != "softcore" {
			t.Errorf("mode %q", after.Mode)
		}
	}
}

func TestClassKeyUnknown(t *testing.T) {
	if _, err := ClassKey(d2.Class(99)); err == nil || !strings.Contains(err.Error(), "Class(99)") {
		t.Errorf("want an error naming the class, got %v", err)
	}
	r, tn := classRunner(t, Config{Hardcore: true})
	if err := (*r.modeApply.Load())(ModeInfo{Mode: Hardcore}, d2.Class(99)); err == nil {
		t.Error("unknown class applied")
	}
	if tn.Snapshot().Mode != "hardcore" {
		t.Error("start overlay lost")
	}
}
