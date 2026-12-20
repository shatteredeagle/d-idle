package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEnsureSocketDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Unix mode bits on Windows")
	}
	root := t.TempDir()

	fresh := filepath.Join(root, "a", "run")
	if err := EnsureSocketDir(fresh); err != nil {
		t.Fatalf("fresh dir: %v", err)
	}
	if fi, _ := os.Stat(fresh); fi.Mode().Perm() != 0o700 {
		t.Errorf("fresh dir mode %v, want 0700", fi.Mode().Perm())
	}

	wide := filepath.Join(root, "wide")
	if err := os.Mkdir(wide, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wide, 0o755); err != nil {
		t.Fatal(err)
	}
	err := EnsureSocketDir(wide)
	if err == nil || !strings.Contains(err.Error(), "0755") {
		t.Errorf("wide dir: err = %v, want a refusal naming the mode", err)
	}

	link := filepath.Join(root, "link")
	if err := os.Symlink(fresh, link); err != nil {
		t.Skip("no symlinks here")
	}
	if err := CheckSocketDir(link); err == nil {
		t.Error("a symlink to a private dir must be refused")
	}
}
