package main

import (
	"encoding/json"
	"os"
	"testing"
)

func runTo(t *testing.T, args ...string) (int, []byte) {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	code := run(append([]string{"--repo", "../.."}, args...), f, os.Stderr)
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return code, b
}

// The run record reported combat.drinkLifePct 55 (source default) while a profile row drinks at 75 (card dtgolden):
// --resolved prints the resolved line and the layer, from the same resolver as the committed golden.
func TestResolvedNamesTheProfileLayer(t *testing.T) {
	code, b := runTo(t, "--app", "--resolved", "--class", "Sorceress", "--build", "lightning")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, b)
	}
	var out struct {
		Resolved []struct{ Key, Value, Layer string }
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	for _, r := range out.Resolved {
		if r.Key == "combat.drinkLifePct" {
			if r.Value != "75" || r.Layer != "profile" {
				t.Fatalf("resolved %+v, want 75 from profile", r)
			}
			code, kb := runTo(t, "--app")
			var cfg struct {
				Knobs map[string]struct {
					Value  float64
					Source string
				}
			}
			if code != 0 || json.Unmarshal(kb, &cfg) != nil || cfg.Knobs["combat.drinkLifePct"].Value != 55 {
				t.Fatalf("knob table: exit %d, %+v", code, cfg.Knobs["combat.drinkLifePct"])
			}
			return
		}
	}
	t.Fatal("no combat.drinkLifePct cell")
}

func TestResolvedBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"--app", "--resolved"},
		{"--app", "--resolved", "--class", "Nosuch"},
		{"--app", "--resolved", "--class", "Paladin", "--build", "nosuchbuild"},
		{"--app", "--resolved", "--class", "Paladin", "--difficulty", "easy"},
	} {
		if code, _ := runTo(t, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}
