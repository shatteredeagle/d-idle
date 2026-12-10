package bot

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/modevars"
)

func modevarsParseTwoClass() (*modevars.Overlay, error) {
	return modevars.Parse([]byte(twoClassOverlay), "hardcore", classNames())
}

// The documented knob order (docs/knobs.md section 1, docs/process/effective-config.md), lowest layer first. TestTunerOrderDocs
// fails when the marker block in those docs and this list differ.
var tunerOrder = []string{
	"code default",
	"handicap profile",
	"mode overlay",
	"app preset and config file (Config.Tuning; player preset, then d.idle preset, then the config file's own keys)",
	"saved tuning.json (instance file or the per-character file swapped in; only keys the player edited)",
	"post hooks (the ladder flag)",
	"earned automations, only for a key the player has not set",
}

// A fake automation that lays two knobs, and the rule the app uses: skip a key the config file or the player set.
func orderAuto(cfg Config) AutoPost {
	return func(t *env.Tuning, playerSet func(string) bool) {
		for k, v := range map[string]float64{"quests.autoGapMin": 10, "quests.autoAll": 1} {
			if _, set := cfg.Tuning[k]; set || playerSet(k) {
				continue
			}
			_ = ApplyOverrides(t, map[string]float64{k: v})
		}
	}
}

func orderEdit(t *testing.T, tn *Tuner, k string, v float64) {
	t.Helper()
	if err := tn.Edit(api.TuneEdit{Overrides: map[string]*float64{k: &v}}); err != nil {
		t.Fatal(err)
	}
}

func orderGap(t *testing.T, tn *Tuner, tune *env.Tuning) (float64, string) {
	t.Helper()
	v, src, err := tn.Value("quests.autoGapMin")
	if err != nil {
		t.Fatal(err)
	}
	if float64(tune.Quests.AutoGapMin) != v {
		t.Fatalf("Value %v disagrees with the tuning %d", v, tune.Quests.AutoGapMin)
	}
	return v, src
}

// Precedence matrix over two heroes (a sorceress and a barbarian overlay, and two characters' files): preset only,
// saved tuning only, automation only, dashboard plus automation on one knob, per-character override.
func TestTunerOrderMatrix(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resourceKnobs()) })
	for _, class := range []string{"sorceress", "barbarian"} {
		t.Run(class, func(t *testing.T) {
			ov, err := modevarsParseTwoClass()
			if err != nil {
				t.Fatal(err)
			}
			inst := t.TempDir()
			state := filepath.Join(inst, "state", "tuning.json")
			if err := os.MkdirAll(filepath.Dir(state), 0o755); err != nil {
				t.Fatal(err)
			}
			newT := func(cfg Config, auto bool) (*Tuner, *env.Tuning) {
				var tune env.Tuning
				var a AutoPost
				if auto {
					a = orderAuto(cfg)
				}
				tn, err := NewTunerAuto(&tune, cfg, state, a)
				if err != nil {
					t.Fatal(err)
				}
				if err := tn.SetMode(Hardcore, ov.Values(class)); err != nil {
					t.Fatal(err)
				}
				return tn, &tune
			}
			gapKey := "quests.autoGapMin"

			// preset only: the preset beats the code default (30)
			preset := Config{Tuning: map[string]float64{gapKey: 20}}
			if tn, tune := newT(preset, false); true {
				if v, src := orderGap(t, tn, tune); v != 20 || src != "config" {
					t.Errorf("preset only: %v from %q", v, src)
				}
			}
			// default only
			if tn, tune := newT(Config{}, false); true {
				if v, src := orderGap(t, tn, tune); v != 30 || src != "default" {
					t.Errorf("default only: %v from %q", v, src)
				}
			}
			// automation only: lays 10 where nothing else set the key
			if tn, tune := newT(Config{}, true); true {
				if v, _ := orderGap(t, tn, tune); v != 10 {
					t.Errorf("automation only: %v, want 10", v)
				}
			}
			// the config file's key beats the automation
			if tn, tune := newT(preset, true); true {
				if v, src := orderGap(t, tn, tune); v != 20 || src != "config" {
					t.Errorf("preset beats automation: %v from %q", v, src)
				}
			}
			// dashboard edit beats the automation, now and after a restart (saved file), and a reset gives the key back
			tn, tune := newT(Config{}, true)
			orderEdit(t, tn, gapKey, 45)
			if v, src := orderGap(t, tn, tune); v != 45 || src != "dashboard" {
				t.Errorf("dashboard vs automation: %v from %q", v, src)
			}
			orderEdit(t, tn, "quests.autoDayCap", 3) // an unrelated edit rebuilds: the first edit must survive
			if v, _ := orderGap(t, tn, tune); v != 45 {
				t.Errorf("an unrelated edit lost the dashboard value: %v", v)
			}
			if tn2, tune2 := newT(Config{}, true); true {
				if v, src := orderGap(t, tn2, tune2); v != 45 || src != "dashboard" {
					t.Errorf("after restart: %v from %q", v, src)
				}
				if tune2.Quests.AutoAll != 1 {
					t.Errorf("the automation knob the player did not touch must still apply: AutoAll %d", tune2.Quests.AutoAll)
				}
				if err := tn2.Edit(api.TuneEdit{Overrides: map[string]*float64{gapKey: nil}}); err != nil {
					t.Fatal(err)
				}
				if v, _ := orderGap(t, tn2, tune2); v != 10 {
					t.Errorf("reset must hand the key back to the automation: %v", v)
				}
			}
			for _, f := range []string{state, state + ".bak"} {
				if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}

			// per-character override: Anna's parked file wins over the preset, Bea has none and must not see Anna's
			park := filepath.Join(inst, "characters", "Anna", "state")
			if err := os.MkdirAll(park, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(park, "tuning.json"), []byte(`{"version":1,"data":{"overrides":{"quests.autoGapMin":55}}}`), 0o644); err != nil {
				t.Fatal(err)
			}
			from := ""
			for _, h := range []struct {
				name string
				want float64
			}{{"Anna", 55}, {"Bea", 20}} {
				if err := charsel.SwapState(inst, from, h.name); err != nil {
					t.Fatal(err)
				}
				from = h.name
				tn, tune := newT(preset, true)
				if v, _ := orderGap(t, tn, tune); v != h.want {
					t.Errorf("%s: %v, want %v", h.name, v, h.want)
				}
			}
		})
	}
}

// Adjacent pairs of the lower layers on one knob (combat.chickenHellPct): overlay < config < saved edit < post hook.
func TestTunerOrderPairs(t *testing.T) {
	regOnceModevars.Do(func() { env.RegisterKnobs(resourceKnobs()) })
	ov, err := modevarsParseTwoClass()
	if err != nil {
		t.Fatal(err)
	}
	const k = "combat.chickenHellPct"
	for class, overlay := range map[string]float64{"sorceress": 48, "barbarian": 35} {
		path := filepath.Join(t.TempDir(), "tuning.json")
		force := func(tt *env.Tuning) { tt.Combat.ChickenHellPct = 99 }
		var tune env.Tuning
		tn, err := NewTuner(&tune, Config{}, path)
		if err != nil {
			t.Fatal(err)
		}
		get := func() (float64, string) {
			v, src, err := tn.Value(k)
			if err != nil {
				t.Fatal(err)
			}
			return v, src
		}
		if err := tn.SetMode(Hardcore, ov.Values(class)); err != nil {
			t.Fatal(err)
		}
		if v, src := get(); v != overlay || src != "overlay" {
			t.Errorf("%s overlay: %v from %q", class, v, src)
		}
		var tune2 env.Tuning
		tn, err = NewTuner(&tune2, Config{Tuning: map[string]float64{k: 40}}, path)
		if err != nil {
			t.Fatal(err)
		}
		if err := tn.SetMode(Hardcore, ov.Values(class)); err != nil {
			t.Fatal(err)
		}
		if v, src := get(); v != 40 || src != "config" {
			t.Errorf("%s config over overlay: %v from %q", class, v, src)
		}
		orderEdit(t, tn, k, 41)
		if v, src := get(); v != 41 || src != "dashboard" {
			t.Errorf("%s dashboard over config: %v from %q", class, v, src)
		}
		var tune3 env.Tuning
		tn, err = NewTuner(&tune3, Config{Tuning: map[string]float64{k: 40}}, path, force)
		if err != nil {
			t.Fatal(err)
		}
		if tune3.Combat.ChickenHellPct != 99 {
			t.Errorf("%s post hook over saved edit: %d", class, tune3.Combat.ChickenHellPct)
		}
	}
}

// The order the docs state is the order this file tests.
func TestTunerOrderDocs(t *testing.T) {
	for _, f := range []string{"../../docs/knobs.md", "../../docs/process/effective-config.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		want := "<!-- knob-order:begin -->\n"
		for i, l := range tunerOrder {
			want += strconv.Itoa(i+1) + ". " + l + "\n"
		}
		want += "<!-- knob-order:end -->"
		if !strings.Contains(string(b), want) {
			t.Errorf("%s: the knob-order marker block differs from tunerOrder in internal/bot/tuner_order_test.go; expected:\n%s", f, want)
		}
	}
}
