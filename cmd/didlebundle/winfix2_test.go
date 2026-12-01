package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineSaveDirs(t *testing.T) {
	env := map[string]string{"USERPROFILE": `C:\Users\u`, "OneDrive": `C:\Users\u\OneDrive`}
	get := func(k string) string { return env[k] }
	got := EngineSaveDirs("windows", get, `D:\Docs`)
	want := []string{
		filepath.Join(`D:\Docs`, "My Games", "d2d", "save"),
		filepath.Join(`C:\Users\u`, "Documents", "My Games", "d2d", "save"),
		filepath.Join(`C:\Users\u\OneDrive`, "Documents", "My Games", "d2d", "save"),
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("windows dirs %v", got)
	}
	if d := EngineSaveDirs("linux", get, ""); len(d) != 0 {
		t.Errorf("linux keeps its saves in the data folder, got %v", d)
	}
	if d := EngineSaveDirs("darwin", func(string) string { return "/Users/u" }, ""); len(d) != 1 || !strings.HasSuffix(d[0], filepath.Join("Preferences", "d2d", "save")) {
		t.Errorf("darwin dirs %v", d)
	}
}

func TestHasEngineSave(t *testing.T) {
	d := t.TempDir()
	if HasEngineSave([]string{d, filepath.Join(d, "nope")}, "Zapp") {
		t.Fatal("empty folder")
	}
	writeFile(t, filepath.Join(d, "Zapp.d2s"), "x", 0o644)
	writeFile(t, filepath.Join(d, "Other.key"), "x", 0o644)
	if !HasEngineSave([]string{d}, "Zapp") || !HasEngineSave([]string{d}, "zapp") {
		t.Fatal("saved hero not found (case must not matter)")
	}
	if HasEngineSave([]string{d}, "Other") {
		t.Fatal("a .key file is not a save")
	}
}

// The data-loss bug of drill 2: a hero saved in the engine's own folder was not seen, so a restart passed a class and
// created a new hero over it.
func TestRunLoadsHeroSavedOutsideData(t *testing.T) {
	d, _, out, errb, game := setupMachine(t)
	saves := t.TempDir()
	d.SaveDirs = []string{saves}
	args := []string{"--game", game, "--name", "Zapp", "--class", "4", "--dry-run"}
	if rc := run(context.Background(), args, d); rc != exitOK || !strings.Contains(out.String(), "--d2d-class 4") {
		t.Fatalf("no save: rc %d\n%s\n%s", rc, out, errb)
	}
	out.Reset()
	writeFile(t, filepath.Join(saves, "Zapp.d2s"), "x", 0o644)
	if rc := run(context.Background(), args, d); rc != exitOK || !strings.Contains(out.String(), "--d2d-class -1") || strings.Contains(out.String(), "--d2d-class 4") {
		t.Fatalf("save present: --class must not create a hero over it: rc %d\n%s\n%s", rc, out, errb)
	}
}

func TestRunAcceptsVerifiedPatch(t *testing.T) {
	d, _, out, errb, game := setupMachine(t)
	writeFile(t, filepath.Join(game, "Patch_D2.mpq"), "MPQ\x1apatch-other", 0o644)
	body := []byte("installer")
	sum := sha256.Sum256(body)
	d.PatchSrc = PatchSource{SHA256: hex.EncodeToString(sum[:])}
	args := []string{"--game", game, "--name", "Zapp", "--class", "1", "--check"}
	if rc := run(context.Background(), args, d); rc != exitSetup || !strings.Contains(errb.String(), "--ignore-version") {
		t.Fatalf("no patch: rc %d %s", rc, errb)
	}
	root := filepath.Dir(d.Exe)
	if err := os.MkdirAll(PatchDir(filepath.Join(root, "data")), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, PatchPath(filepath.Join(root, "data")), "not the installer", 0o644)
	errb.Reset()
	if rc := run(context.Background(), args, d); rc != exitSetup {
		t.Fatalf("a wrong file in the patch folder was accepted: rc %d", rc)
	}
	writeFile(t, PatchPath(filepath.Join(root, "data")), string(body), 0o644)
	errb.Reset()
	if rc := run(context.Background(), args, d); rc != exitOK || !strings.Contains(out.String(), "patch layer") {
		t.Fatalf("verified patch: rc %d\n%s\n%s", rc, out, errb)
	}
}

func TestRunRefusesLongBundlePathOnWindows(t *testing.T) {
	d, _, _, errb, game := setupMachine(t)
	root := filepath.Join(t.TempDir(), strings.Repeat("d", 100), strings.Repeat("e", 100))
	for _, f := range []string{"bin/d2bot.exe", "bin/d2dview.exe", "d2d/d2d.exe", "didle.exe", "licenses/GPL.txt", "SOURCE.txt"} {
		writeFile(t, filepath.Join(root, f), "x", 0o755)
	}
	d.GOOS, d.Exe = "windows", filepath.Join(root, "didle.exe")
	args := []string{"--game", game, "--name", "Zapp", "--class", "1", "--check"}
	if rc := run(context.Background(), args, d); rc != exitSetup || !strings.Contains(errb.String(), "too long for Windows") {
		t.Fatalf("long path: rc %d %s", rc, errb)
	}
	if _, err := os.Stat(filepath.Join(root, "data")); err == nil {
		t.Error("the refusal came after the data folder was created")
	}
}
