package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

// mirrorFixture builds a real repo with an origin that holds its main, runs tools/mirrorfacts.sh in it (the dispatcher side)
// and copies the tree without .git to a mirror dir (the lab side). It returns the repo and a func that mirrors again.
func mirrorFixture(t *testing.T) (repo string, mirror func() string) {
	t.Helper()
	for _, b := range []string{"git", "sha256sum", "bash"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skip("no " + b)
		}
	}
	origin := t.TempDir()
	gitIn(t, origin, "init", "-q", "--bare")
	repo = t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	gitIn(t, repo, "remote", "add", "origin", origin)
	sd := filepath.Join(repo, "data", "seeds")
	if err := os.MkdirAll(filepath.Join(sd, "heldout.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(sd, "heldout.json"), []byte(`{"seeds":[101]}`), 0o644)
	os.WriteFile(filepath.Join(sd, "heldout.d", "x.json"), []byte(`{"x":{"seeds":{"Paladin":[4000],"Sorceress":[4100]}}}`), 0o644)
	os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("/MIRROR_FACTS.json\n"), 0o644)
	os.MkdirAll(filepath.Join(repo, "tools"), 0o755)
	script, err := os.ReadFile("../../tools/mirrorfacts.sh")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(repo, "tools", "mirrorfacts.sh"), script, 0o755)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "one")
	gitIn(t, repo, "push", "-q", "origin", "main")
	return repo, func() string {
		t.Helper()
		if out, err := exec.Command("bash", filepath.Join(repo, "tools", "mirrorfacts.sh")).CombinedOutput(); err != nil {
			t.Fatalf("mirrorfacts.sh: %v\n%s", err, out)
		}
		m := t.TempDir()
		if out, err := exec.Command("sh", "-c", "cp -R \"$1\"/. \"$2\"/ && rm -rf \"$2\"/.git", "cp", repo, m).CombinedOutput(); err != nil {
			t.Fatalf("mirror copy: %v\n%s", err, out)
		}
		return m
	}
}

func labelFor(class string, seed int64, b *scenario.RunBasis) (string, string) {
	r := scenario.Result{Run: scenario.Run{ID: "arena", Class: class, Seed: seed}, Status: scenario.Green,
		State: &scenario.State{Version: scenario.StateVersion, Source: "d2d"}, Basis: b,
		Tags: []string{scenario.SetupEquipped, scenario.GearTierTagPrefix + class + "/T18"}}
	ok := true
	r.WornStartOK = &ok
	return scenario.RunLabelOf(r)
}

// A clean mirror of a commit on origin/main with a registered seed is Verified, for two classes; the facts come from the
// dispatcher script and the register hash matches the Go side.
func TestMirrorFactsVerified(t *testing.T) {
	_, mirror := mirrorFixture(t)
	m := mirror()
	for class, seed := range map[string]int64{"Paladin": 4000, "Sorceress": 4100} {
		b := runBasis(scenario.Scenario{}, scenario.Run{Seed: seed}, filepath.Join(m, "data"))
		if b.Source != "mirror" || !b.SeedRegistered || !b.TreeClean || !b.OnMain || b.Note != "" {
			t.Fatalf("%s: %+v", class, b)
		}
		if l, why := labelFor(class, seed, b); l != scenario.RunVerified {
			t.Errorf("%s: %s %q", class, l, why)
		}
		// the class's seed registered under the other class's list is still a listed seed; an unlisted one is not
		if b := runBasis(scenario.Scenario{}, scenario.Run{Seed: seed + 1}, m); b.SeedRegistered {
			t.Errorf("%s: unlisted seed registered", class)
		}
		if l, why := labelFor(class, seed+1, runBasis(scenario.Scenario{}, scenario.Run{Seed: seed + 1}, m)); l != scenario.RunUnverified || !strings.Contains(why, "not registered") {
			t.Errorf("%s unlisted: %s %q", class, l, why)
		}
	}
}

func TestMirrorFactsDirtyAndOffMain(t *testing.T) {
	repo, mirror := mirrorFixture(t)
	os.WriteFile(filepath.Join(repo, "stray.txt"), []byte("x"), 0o644) // untracked counts
	b := runBasis(scenario.Scenario{}, scenario.Run{Seed: 4000}, mirror())
	if b.TreeClean || !b.SeedRegistered {
		t.Fatalf("dirty: %+v", b)
	}
	if l, why := labelFor("Paladin", 4000, b); l != scenario.RunUnverified || !strings.Contains(why, "dirty tree") || !strings.Contains(why, "dispatching tree was dirty") {
		t.Errorf("dirty: %s %q", l, why)
	}
	os.Remove(filepath.Join(repo, "stray.txt"))
	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("x"), 0o644)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "local only")
	b = runBasis(scenario.Scenario{}, scenario.Run{Seed: 4100}, mirror())
	if !b.TreeClean || b.OnMain {
		t.Fatalf("off main: %+v", b)
	}
	if l, why := labelFor("Sorceress", 4100, b); l != scenario.RunUnverified || !strings.Contains(why, "not on origin/main") {
		t.Errorf("off main: %s %q", l, why)
	}
}

// A register edited in the mirror, a facts file edited by hand and a missing facts file never give a clean basis.
func TestMirrorFactsTampered(t *testing.T) {
	_, mirror := mirrorFixture(t)
	m := mirror()
	os.WriteFile(filepath.Join(m, "data", "seeds", "heldout.d", "x.json"), []byte(`{"x":{"seeds":{"Paladin":[4000,5555]}}}`), 0o644)
	b := runBasis(scenario.Scenario{}, scenario.Run{Seed: 5555}, m)
	if b.SeedRegistered || b.TreeClean || !strings.Contains(b.Note, "register differs") {
		t.Errorf("edited register: %+v", b)
	}
	if l, why := labelFor("Paladin", 4000, runBasis(scenario.Scenario{}, scenario.Run{Seed: 4000}, m)); l != scenario.RunUnverified || !strings.Contains(why, "register differs") {
		t.Errorf("edited register, listed seed: %s %q", l, why)
	}
	m2 := mirror()
	f := filepath.Join(m2, scenario.MirrorFactsFile)
	raw, _ := os.ReadFile(f)
	os.WriteFile(f, []byte(strings.Replace(string(raw), `"on_main":true`, `"on_main":false`, 1)), 0o644)
	if b := runBasis(scenario.Scenario{}, scenario.Run{Seed: 4000}, m2); b.TreeClean || b.OnMain || !strings.Contains(b.Note, "facts hash") {
		t.Errorf("edited facts: %+v", b)
	}
	os.Remove(f)
	if b := runBasis(scenario.Scenario{}, scenario.Run{Seed: 4000}, m2); b.SeedRegistered || b.TreeClean || b.Source != "git" {
		t.Errorf("no facts file: %+v", b)
	}
}
