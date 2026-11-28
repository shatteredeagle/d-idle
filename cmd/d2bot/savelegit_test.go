package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/data"
)

// ops save check --legit: the audit follows the validity line, never changes the file or the exit code.
func TestOpsSaveCheckLegit(t *testing.T) {
	corpus := os.Getenv("D2LEGIT_CORPUS") // lab-only golden saves (internal/legit golden_test.go)
	if corpus == "" {
		t.Skip("no golden save corpus: set D2LEGIT_CORPUS")
	}
	src, err := os.ReadFile(filepath.Join(corpus, "paladin.d2s"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := d2s.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.SetStat(14, uint32(10000*f.Level()+1)); err != nil { // purse over the cap
		t.Fatal(err)
	}
	dir, state := t.TempDir(), t.TempDir()
	live := filepath.Join(dir, "Doofer.d2s")
	run := func(b []byte, args ...string) (int, string) {
		t.Helper()
		if err := os.WriteFile(live, b, 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		code, err := opsSave(append([]string{"check", "--save", dir, "--state", state}, args...), &out)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(live); !bytes.Equal(got, b) {
			t.Fatal("ops save check changed the file")
		}
		return code, out.String()
	}
	code, out := run(src, "--legit", "--tables", filepath.Join(t.TempDir(), "none"))
	if code != 0 || !strings.Contains(out, "legit\t"+live+"\tunchecked (no tables") {
		t.Fatalf("no tables: %d %s", code, out)
	}
	if _, out := run(src); strings.Contains(out, "legit") {
		t.Fatalf("legit without the flag: %s", out)
	}
	home, _ := os.UserHomeDir()
	tables := filepath.Join(home, ".local", "share", "d2bot", "cache", "tables")
	if _, err := data.Load(tables); err != nil {
		t.Skipf("no extracted game tables: %v", err)
	}
	if code, out := run(src, "--legit", "--tables", tables); code != 0 || !strings.Contains(out, "legit: clean (Paladin level 19") {
		t.Fatalf("clean save: %d %s", code, out)
	}
	if code, out := run(f.Bytes(), "--legit", "--tables", tables); code != 0 || !strings.Contains(out, "IMPOSSIBLE") || !strings.Contains(out, "legit-finding\t"+live+"\tG1\timpossible") {
		t.Fatalf("mutant: %d %s", code, out)
	}
}
