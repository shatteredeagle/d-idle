package didleupdate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutoCheckAtMostOncePerDay(t *testing.T) {
	dir := t.TempDir()
	t0 := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	if !AutoCheckTake(dir, t0) {
		t.Fatal("first check must be due")
	}
	for _, d := range []time.Duration{0, time.Minute, 23*time.Hour + 59*time.Minute} {
		if AutoCheckTake(dir, t0.Add(d)) {
			t.Fatalf("second check %v later was allowed", d)
		}
	}
	if !AutoCheckTake(dir, t0.Add(24*time.Hour)) {
		t.Fatal("a day later must be due")
	}
	if AutoCheckTake(dir, t0.Add(25*time.Hour)) {
		t.Fatal("the stamp did not move on the second take")
	}
	// clock moved back: due, not stuck forever
	if !AutoCheckTake(dir, t0.Add(-48*time.Hour)) {
		t.Fatal("a stamp in the future must not block")
	}
	// damaged stamp: due
	os.WriteFile(filepath.Join(dir, "update", autoCheckFile), []byte("x"), 0o644)
	if !AutoCheckTake(dir, t0) {
		t.Fatal("a damaged stamp must mean due")
	}
}

func TestSetUpdateCheckKeepsOtherKeys(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "didle.json")
	os.WriteFile(p, []byte(`{"schema":1,"hero":"Ann","notify":{"off":true}}`), 0o644)
	if err := SetUpdateCheck(dir, true); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	for _, w := range []string{`"update_check": true`, `"hero": "Ann"`, `"schema": 1`, `"off": true`} {
		if !strings.Contains(string(b), w) {
			t.Fatalf("missing %s in %s", w, b)
		}
	}
	if err := SetUpdateCheck(dir, false); err != nil {
		t.Fatal(err)
	}
	if b, _ = os.ReadFile(p); strings.Contains(string(b), "update_check") || !strings.Contains(string(b), "Ann") {
		t.Fatalf("off must drop the key and keep the rest: %s", b)
	}
	os.WriteFile(p, []byte("{"), 0o644)
	if err := SetUpdateCheck(dir, true); err == nil {
		t.Fatal("a damaged didle.json was overwritten")
	}
	if b, _ = os.ReadFile(p); string(b) != "{" {
		t.Fatal("the damaged file was changed")
	}
}

func TestAdapterSettingsRow(t *testing.T) {
	dir := t.TempDir()
	a := NewAdapter(AdapterConfig{DataDir: dir, Running: "0.1.6"})
	if !a.SettingsAvailable() || a.CheckOnStart() {
		t.Fatal("off by default, available with a data folder")
	}
	if err := a.SetCheckOnStart(true); err != nil || !a.CheckOnStart() {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "didle.json")); !strings.Contains(string(b), "update_check") {
		t.Fatalf("not saved: %s", b)
	}
	off := NewAdapter(AdapterConfig{DataDir: dir, Running: "0.1.6", Disabled: CopyNotEnabled})
	if off.SettingsAvailable() || off.SetCheckOnStart(true) == nil {
		t.Fatal("a build that cannot update must not keep the setting")
	}
}

func TestNewNotifyDeskPath(t *testing.T) {
	dir := t.TempDir()
	d := NewNotifyDesk(filepath.Join(dir, "didle.json"))
	if err := d.SetEvent("vault-full", false); err != nil {
		t.Fatal(err)
	}
	if v, ok := d.Events()["vault-full"]; !ok || v {
		t.Errorf("%v", d.Events())
	}
	if d.SetEvent("typo", true) == nil {
		t.Error("unknown kind")
	}
}
