package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrepareRunDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Unix mode bits or symlink rules on Windows")
	}
	root := t.TempDir()
	fresh := filepath.Join(root, "run")
	if err := prepareRunDir(fresh); err != nil {
		t.Fatalf("fresh dir: %v", err)
	}
	if fi, _ := os.Stat(fresh); fi.Mode().Perm() != 0o700 {
		t.Errorf("fresh dir mode %v, want 0700", fi.Mode().Perm())
	}
	if err := prepareRunDir(fresh); err != nil {
		t.Errorf("own private dir reused: %v", err)
	}
	wide := filepath.Join(root, "wide")
	if err := os.Mkdir(wide, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wide, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := prepareRunDir(wide); err == nil {
		t.Error("a run dir with group bits must be refused")
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(fresh, link); err != nil {
		t.Skip("no symlinks here")
	}
	if err := prepareRunDir(link); err == nil {
		t.Error("a symlinked run dir must be refused")
	}
}
