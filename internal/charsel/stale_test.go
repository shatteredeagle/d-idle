package charsel

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func put(t *testing.T, p, s string, age time.Duration) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	m := time.Now().Add(-age)
	_ = os.Chtimes(p, m, m)
}

func rd(p string) string { b, _ := os.ReadFile(p); return string(b) }

// The owner's Mac: a parked goals.json and ledger.json of Doofer from an earlier switch, plus a state file, are still
// there when Doofer is parked again. The switch must go through, keep the newer copy parked and keep the older one.
func TestSwapParksOverStaleParkedFiles(t *testing.T) {
	for _, pair := range [][2]string{{"Doofer", "Neccy"}, {"Zapp", "Holy"}} { // two characters
		from, to := pair[0], pair[1]
		inst := t.TempDir()
		put(t, filepath.Join(inst, "goals.json"), "live-goals", 0)
		put(t, filepath.Join(inst, "ledger.json"), "live-ledger", 0)
		put(t, filepath.Join(inst, "state", "tuning.json"), "live-tuning", 48*time.Hour) // OLDER than the parked copy
		put(t, filepath.Join(inst, "characters", from, "goals.json"), "old-goals", 72*time.Hour)
		put(t, filepath.Join(inst, "characters", from, "ledger.json"), "old-ledger", 72*time.Hour)
		put(t, filepath.Join(inst, "characters", from, "state", "tuning.json"), "parked-tuning", time.Hour)
		put(t, filepath.Join(inst, "characters", to, "goals.json"), "to-goals", time.Hour)
		if err := SwapState(inst, from, to); err != nil {
			t.Fatalf("%s->%s: %v", from, to, err)
		}
		p := filepath.Join(inst, "characters", from)
		if rd(filepath.Join(p, "goals.json")) != "live-goals" || rd(filepath.Join(p, "ledger.json")) != "live-ledger" {
			t.Errorf("the newer live files must be parked")
		}
		if rd(filepath.Join(p, "state", "tuning.json")) != "parked-tuning" {
			t.Errorf("the newer parked tuning must stay")
		}
		if rd(filepath.Join(inst, "goals.json")) != "to-goals" {
			t.Errorf("the new hero's goals not live")
		}
		kept := map[string]bool{}
		_ = filepath.WalkDir(filepath.Join(inst, StaleDir), func(q string, d os.DirEntry, _ error) error {
			if !d.IsDir() {
				kept[rd(q)] = true
			}
			return nil
		})
		for _, want := range []string{"old-goals", "old-ledger", "live-tuning"} {
			if !kept[want] {
				t.Errorf("%s: %q was not kept aside: %v", from, want, kept)
			}
		}
	}
}

func TestHealSetsActiveBackToTheOwnerOfTheLiveFiles(t *testing.T) {
	d := t.TempDir()
	if Heal(d) != "" {
		t.Fatal("healed with no owner file")
	}
	_ = WriteOwner(d, "Doofer")
	_ = WriteActive(d, "Neccy") // a switch that died after writing active-char
	if got := Heal(d); got != "Doofer" || ReadActive(d) != "Doofer" {
		t.Fatalf("heal %q active %q", got, ReadActive(d))
	}
	if Heal(d) != "" {
		t.Error("heal not idempotent")
	}
}

func TestCheckSwapRefusesBadNamesAndUnwritableState(t *testing.T) {
	d := t.TempDir()
	if CheckSwap(d, "Doofer", "../x") == nil {
		t.Error("bad name accepted")
	}
	if err := CheckSwap(d, "Doofer", "Neccy"); err != nil {
		t.Error(err)
	}
	os.WriteFile(filepath.Join(d, "characters-stale"), nil, 0o600) // a file where the folder must be
	os.RemoveAll(filepath.Join(d, StaleDir))
	os.WriteFile(filepath.Join(d, StaleDir), nil, 0o600)
	if CheckSwap(d, "Doofer", "Neccy") == nil {
		t.Error("an unwritable state folder passed the preflight")
	}
}
