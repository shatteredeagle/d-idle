package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	oldV, oldC := bundleVersion, botCommit
	defer func() { bundleVersion, botCommit = oldV, oldC }()
	bundleVersion, botCommit = "1.2.3", "abc123"
	d, _, out, errb, _ := setupMachine(t)
	if rc := run(context.Background(), []string{"--version"}, d); rc != exitOK {
		t.Fatalf("rc %d %s", rc, errb)
	}
	if got := strings.TrimSpace(out.String()); got != "didle 1.2.3 (bot commit abc123)" {
		t.Errorf("--version: %q", got)
	}
}

func TestDryRunJSONVersion(t *testing.T) {
	oldV, oldC := bundleVersion, botCommit
	defer func() { bundleVersion, botCommit = oldV, oldC }()
	bundleVersion, botCommit = "9.9", "deadbeef"
	d, _, out, errb, game := setupMachine(t)
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1", "--dry-run", "--json"}, d); rc != exitOK {
		t.Fatalf("rc %d %s", rc, errb)
	}
	var p struct{ Version string }
	if err := json.Unmarshal(out.Bytes(), &p); err != nil || p.Version != "didle 9.9 (bot commit deadbeef)" {
		t.Errorf("json version %q %v", p.Version, err)
	}
}

func TestSettingsSchema(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "didle.json")
	// older file without the key loads as schema 1 and is saved with it
	writeFile(t, f, `{"game":"/g","name":"Hero"}`, 0o600)
	s, err := LoadSettings(f)
	if err != nil || s.Schema != 1 || s.Name != "Hero" {
		t.Fatalf("old file: %+v %v", s, err)
	}
	if err := SaveSettings(f, s); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); !strings.Contains(string(b), `"schema": 1`) {
		t.Errorf("saved file lacks schema: %s", b)
	}
	// a newer schema is refused with the file name and the advice
	writeFile(t, f, `{"schema":2,"game":"/g"}`, 0o600)
	if _, err := LoadSettings(f); err == nil || !strings.Contains(err.Error(), f) || !strings.Contains(err.Error(), "matches it") {
		t.Errorf("newer schema: %v", err)
	}
}

func TestRunRefusesNewerSchema(t *testing.T) {
	d, fr, _, errb, game := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	if err := os.MkdirAll(data, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(data, "didle.json"), `{"schema":7}`, 0o600)
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1"}, d); rc != exitSetup || !strings.Contains(errb.String(), "schema 7") {
		t.Errorf("rc %d %s", rc, errb)
	}
	if fr.events() != "" {
		t.Errorf("started anyway: %s", fr.events())
	}
}

func TestDataVersionRecorded(t *testing.T) {
	oldV, oldC := bundleVersion, botCommit
	defer func() { bundleVersion, botCommit = oldV, oldC }()
	bundleVersion, botCommit = "1.0", "c1"
	dir := t.TempDir()
	if err := recordDataVersion(dir); err != nil {
		t.Fatal(err)
	}
	bundleVersion = "2.0"
	if err := recordDataVersion(dir); err != nil { // the first bundle's record stays
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "VERSION")); strings.TrimSpace(string(b)) != "didle 1.0 (bot commit c1)" {
		t.Errorf("data/VERSION: %q", b)
	}
}
