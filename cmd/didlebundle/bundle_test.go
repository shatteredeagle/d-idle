package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func exe() *fstest.MapFile   { return &fstest.MapFile{Data: []byte("x"), Mode: 0o755} }
func plain() *fstest.MapFile { return &fstest.MapFile{Data: []byte("x"), Mode: 0o644} }

func goodBundle() fstest.MapFS {
	return fstest.MapFS{
		"bin/d2bot": exe(), "bin/d2dview": exe(), "d2d/d2d": exe(),
		"licenses/GPL-3.0.txt": plain(), "SOURCE.txt": plain(),
	}
}

func TestFindLayout(t *testing.T) {
	// the Linux names and the MapFS modes, whatever the host is
	defer func(old bool) { hostHasModeBits = old }(hostHasModeBits)
	hostHasModeBits = true
	l, err := FindLayoutOS(goodBundle(), "/opt/didle", "linux")
	if err != nil {
		t.Fatal(err)
	}
	if l.Bot != pj("/opt/didle/bin/d2bot") || l.Daemon != pj("/opt/didle/d2d/d2d") || l.Data != pj("/opt/didle/data") {
		t.Fatalf("layout %+v", l)
	}
	cases := map[string]struct {
		drop string
		want string
	}{
		"no bot":     {"bin/d2bot", "bin/d2bot is missing"},
		"no d2d":     {"d2d/d2d", "d2d/d2d is missing"},
		"no source":  {"SOURCE.txt", "SOURCE.txt is missing"},
		"no license": {"licenses/GPL-3.0.txt", "licenses/ is missing"},
	}
	for name, c := range cases {
		fsys := goodBundle()
		delete(fsys, c.drop)
		if _, err := FindLayoutOS(fsys, "/b", "linux"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want %q", name, err, c.want)
		}
	}
	fsys := goodBundle()
	fsys["d2d/d2d"] = plain()
	if _, err := FindLayoutOS(fsys, "/b", "linux"); err == nil || !strings.Contains(err.Error(), "not executable") {
		t.Errorf("non-exec: %v", err)
	}
}

// mpq is a tiny stand-in with the real header; sizes are checked against the tiny tables below.
func mpq(body string) *fstest.MapFile {
	return &fstest.MapFile{Data: append([]byte("MPQ\x1a"), body...)}
}

func tinyTables(patchBody string) Tables {
	sum := sha256.Sum256(append([]byte("MPQ\x1a"), patchBody...))
	return Tables{
		Files: []FileSpec{{Name: "d2data.mpq", Required: true, MinSize: 8}, {Name: "Patch_D2.mpq", Required: true, MinSize: 8},
			{Name: "d2music.mpq", Why: "music"}},
		PatchSHA256: []string{hex.EncodeToString(sum[:])},
	}
}

func goodGame() fstest.MapFS {
	return fstest.MapFS{"D2DATA.MPQ": mpq("data-data"), "patch_d2.mpq": mpq("patch-114d")}
}

func TestCheckGame(t *testing.T) {
	tb := tinyTables("patch-114d")
	g := CheckGame(goodGame(), tb)
	if g.Verdict != VerdictOK || g.Version != "1.14d" || !g.Launchable(false) {
		t.Fatalf("good game: %+v", g)
	}

	nopatch := tinyTables("patch-114d")
	nopatch.PatchSHA256 = nil
	if g := CheckGame(goodGame(), nopatch); g.Verdict != VerdictUnconfirmed || g.SHA256 == "" || !g.Launchable(false) {
		t.Errorf("unconfirmed: %+v", g)
	}

	other := fstest.MapFS{"d2data.mpq": mpq("data-data"), "Patch_D2.mpq": mpq("patch-other")}
	if g := CheckGame(other, tb); g.Verdict != VerdictWrongVersion || g.Launchable(false) || !g.Launchable(true) {
		t.Errorf("wrong version: %+v", g)
	}

	cases := map[string]struct {
		fs   fstest.MapFS
		want string
	}{
		"resurrected": {fstest.MapFS{"Diablo II Resurrected Launcher.exe": plain()}, VerdictResurrected},
		"missing":     {fstest.MapFS{"d2data.mpq": mpq("data-data"), "d2music.mpq": mpq("m")}, VerdictMissing},
		"not mpq":     {fstest.MapFS{"d2data.mpq": plain(), "Patch_D2.mpq": mpq("patch-114d")}, VerdictNotMPQ},
		"too small":   {fstest.MapFS{"d2data.mpq": mpq("x"), "Patch_D2.mpq": mpq("patch-114d")}, VerdictTooSmall},
		"mixed":       {fstest.MapFS{"d2data.mpq": mpq("x"), "d2music.mpq": mpq("m")}, VerdictProblems},
		"empty":       {fstest.MapFS{}, VerdictResurrected},
	}
	for name, c := range cases {
		if g := CheckGame(c.fs, tb); g.Verdict != c.want || g.Launchable(true) || g.Fix == "" {
			t.Errorf("%s: %+v, want %s", name, g, c.want)
		}
	}
}

func TestCheckGameOneLevelDown(t *testing.T) {
	fsys := fstest.MapFS{"Diablo II/d2data.mpq": mpq("data-data"), "Diablo II/Patch_D2.mpq": mpq("patch-114d")}
	g := CheckGame(fsys, tinyTables("patch-114d"))
	if g.Verdict != VerdictOK || g.Sub != "Diablo II" {
		t.Fatalf("%+v", g)
	}
	// two sub folders: no search
	fsys["Other/readme.txt"] = plain()
	if g := CheckGame(fsys, tinyTables("patch-114d")); g.Verdict == VerdictOK {
		t.Fatalf("searched %+v", g)
	}
}

func TestNoFolder(t *testing.T) {
	if g := CheckGame(os.DirFS("/nonexistent-didle-test"), tinyTables("p")); g.Verdict != VerdictNoFolder {
		t.Fatalf("%+v", g)
	}
}

// The embedded table must not drift from the wizard's (same files, same floors, same pinned hash).
func TestTablesMatchSetup(t *testing.T) {
	raw := readRepoFile(t, "../d2dsetup/tables.json")
	var setup Tables
	if err := json.Unmarshal(raw, &setup); err != nil {
		t.Fatal(err)
	}
	mine, err := LoadTables()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(setup, mine) {
		t.Fatalf("gamefiles.json differs from cmd/d2dsetup/tables.json:\n%+v\n%+v", mine, setup)
	}
}

func TestSettings(t *testing.T) {
	dir := t.TempDir()
	f := dir + "/didle.json"
	if s, err := LoadSettings(f); err != nil || s != (Settings{}) {
		t.Fatalf("missing file: %v %v", s, err)
	}
	c := 3
	in := Settings{Game: "/g", Name: "Hero", Class: &c}
	if err := SaveSettings(f, in); err != nil {
		t.Fatal(err)
	}
	out, err := LoadSettings(f)
	if err != nil || out.Game != "/g" || out.Name != "Hero" || *out.Class != 3 {
		t.Fatalf("%+v %v", out, err)
	}
	os.WriteFile(f, []byte("{nope"), 0o600)
	if _, err := LoadSettings(f); err == nil {
		t.Fatal("bad json accepted")
	}

	v, err := in.Validate()
	if err != nil || v.Access != AccessLoopback || v.Goals != DefaultGoals {
		t.Fatalf("%+v %v", v, err)
	}
	for _, bad := range []Settings{{Name: "Hero"}, {Game: "/g"}, {Game: "/g", Name: "H"}, {Game: "/g", Name: "Hero", Access: "world"}} {
		if _, err := bad.Validate(); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	for n, ok := range map[string]bool{"Zapp": true, "Ab": true, "a-b_c": true, "-ab": false, "ab_": false, "A": false, "Abcdefghijklmnop": false, "A1": false, "": false} {
		if (ValidName(n) == nil) != ok {
			t.Errorf("ValidName(%q) = %v", n, ValidName(n))
		}
	}
}

func TestHasSave(t *testing.T) {
	d := fstest.MapFS{"save/Zapp.d2s": plain(), "instances/i1/d2d/config/d2d/save/Old.d2s": plain(), "config/d2d/save/Holy.d2s": plain()}
	if !HasSave(d, "Zapp") || HasSave(d, "Holy") || HasSave(d, "Old") || HasSave(d, "Nope") {
		t.Fatal("HasSave looks only in <data>/save")
	}
	if !HasLegacySave(d, "Holy") || !HasLegacySave(d, "Old") || HasLegacySave(d, "Zapp") {
		t.Fatal("HasLegacySave")
	}
}
