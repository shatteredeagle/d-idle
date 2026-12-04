package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCandidateDirsMacBottles(t *testing.T) {
	home := t.TempDir()
	bottle := filepath.Join(home, "Library", "Application Support", "CrossOver", "Bottles", "Win10", "drive_c", "Program Files (x86)", "Diablo II")
	if err := os.MkdirAll(bottle, 0o755); err != nil {
		t.Fatal(err)
	}
	got := CandidateDirs("darwin", home)
	if got[0] != "/Applications/Diablo II" || !slices.Contains(got, filepath.Join(home, "Games", "Diablo II")) || !slices.Contains(got, bottle) {
		t.Errorf("candidates %v", got)
	}
	for _, c := range got {
		if filepath.Base(filepath.Dir(c)) == "Downloads" || filepath.Base(filepath.Dir(c)) == "Documents" || filepath.Base(filepath.Dir(c)) == "Desktop" {
			t.Errorf("privacy-prompting folder probed: %s", c)
		}
	}
}
