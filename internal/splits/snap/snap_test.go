package snap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

func fakeSave(t *testing.T, hero string) string {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, hero+".d2s"), []byte("save-"+hero), 0o600)
	os.WriteFile(filepath.Join(d, "shared.d2x"), []byte("stash"), 0o600)
	return d
}

func meta(hero, label string) Meta {
	return Meta{Run: "Run-1", Split: "smith", Class: "Paladin", Hero: hero, Clvl: 14, GameMin: 300, Label: label, Seed: 11, ForkPin: "abc", BotCommit: "def"}
}

func TestCaptureRestoreRoundTripTwoClasses(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		root := t.TempDir()
		m := meta("Testy", "CHEATED")
		m.Class = class
		man, err := Capture(fakeSave(t, "Testy"), root, m, time.Now())
		if err != nil || len(man.Files) != 2 || man.Key != "run-1__smith" {
			t.Fatalf("%s: %+v %v", class, man, err)
		}
		if _, err := Capture(fakeSave(t, "Testy"), root, m, time.Now()); err == nil {
			t.Fatal("overwrote a snapshot")
		}
		dest, logp := t.TempDir(), filepath.Join(t.TempDir(), "tc.md")
		os.WriteFile(logp, []byte("| h |\n"), 0o644)
		if _, err := Restore(root, man.Key, "i3", dest, logp, time.Now()); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(dest, "Testy.d2s")); string(b) != "save-Testy" {
			t.Fatalf("restored %q", b)
		}
		if b, _ := os.ReadFile(logp); !strings.Contains(string(b), "resumedFrom Run-1/smith") || !strings.Contains(string(b), "CHEATED") {
			t.Fatalf("log %q", b)
		}
		hs, err := scenario.LoadHeroSet(root, man.Key) // the corpus loader accepts it: pre.from_save works
		if err != nil || hs.Provenance != "CHEATED" {
			t.Fatalf("%+v %v", hs, err)
		}
	}
}

func TestRestoreRefusals(t *testing.T) {
	root := t.TempDir()
	man, err := Capture(fakeSave(t, "Realhero"), root, meta("Realhero", "CHEATED"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(root, man.Key, "i3", t.TempDir(), "", time.Now()); err == nil {
		t.Fatal("restored a non-throwaway hero")
	}
	man, _ = Capture(fakeSave(t, "Testy"), root, Meta{Run: "r2", Split: "den", Class: "Paladin", Hero: "Testy", Label: "SETUP-EQUIPPED"}, time.Now())
	if _, err := Restore(root, man.Key, "i0", t.TempDir(), "", time.Now()); err == nil {
		t.Fatal("restored on i0")
	}
	over := fakeSave(t, "Realhero") // target already holds a real hero
	if _, err := Restore(root, man.Key, "i2", over, "", time.Now()); err == nil {
		t.Fatal("overwrote a real hero")
	}
	if _, err := Capture(fakeSave(t, "Testy"), root, meta("Testy", ""), time.Now()); err == nil {
		t.Fatal("unlabelled snapshot accepted")
	}
}

func TestRefusesRepoRootAndPrune(t *testing.T) {
	repo := t.TempDir()
	os.Mkdir(filepath.Join(repo, ".git"), 0o755)
	if _, err := Capture(fakeSave(t, "Testy"), filepath.Join(repo, "snaps"), meta("Testy", "CHEATED"), time.Now()); err == nil {
		t.Fatal("captured into a repo")
	}
	root, now := t.TempDir(), time.Now()
	for i, s := range []string{"den", "cain", "smith"} {
		m := meta("Testy", "CHEATED")
		m.Split = s
		if _, err := Capture(fakeSave(t, "Testy"), root, m, now.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if gone, _ := Prune(root, 2, 0, now, true); len(gone) != 1 || gone[0] != "run-1__den" {
		t.Fatalf("keep 2: %v", gone)
	}
	if gone, _ := Prune(root, 0, 90*time.Minute, now.Add(3*time.Hour), false); len(gone) != 2 || len(List(root)) != 1 {
		t.Fatalf("age: %v left %d", gone, len(List(root)))
	}
}

func TestRestoreLabTarget(t *testing.T) {
	root := t.TempDir()
	man, err := Capture(fakeSave(t, "Pgloadoutep13"), root, meta("Pgloadoutep13", "EARNED"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	if _, err := Restore(root, man.Key, "lab", dest, "", time.Now()); err != nil {
		t.Fatalf("a runner-named hero restores into a lab dir: %v", err)
	}
	if _, err := Restore(root, man.Key, "i2", t.TempDir(), "", time.Now()); err == nil {
		t.Fatal("a runner-named hero restored on a live instance")
	}
	if _, err := Restore(root, man.Key, "lab", fakeSave(t, "Realhero"), "", time.Now()); err == nil {
		t.Fatal("lab target overwrote a real hero")
	}
	if rm, err := ReadManifest(root, man.Key); err != nil || rm.Hero != "Pgloadoutep13" {
		t.Fatalf("%+v %v", rm, err)
	}
}
