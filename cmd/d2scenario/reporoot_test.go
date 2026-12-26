package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepoRootForOutsideDir(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "release"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "release", "fork-pins.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir() // a scenario dir that is not under the repo
	t.Chdir(repo)
	if got := repoRootFor(outside); got != "." {
		t.Errorf("outside dir: got %q, want the working directory", got)
	}
	inside := filepath.Join(repo, "tools", "x")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := repoRootFor(inside); filepath.Clean(got) != filepath.Join(inside, "..", "..") && filepath.Clean(got) != repo {
		t.Errorf("inside dir: got %q", got)
	}
}
