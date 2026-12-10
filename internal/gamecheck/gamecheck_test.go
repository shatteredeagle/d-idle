package gamecheck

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

func mpq(body string) *fstest.MapFile {
	return &fstest.MapFile{Data: append([]byte("MPQ\x1a"), body...)}
}

func tiny(patch string) Tables {
	sum := sha256.Sum256(append([]byte("MPQ\x1a"), patch...))
	return Tables{
		Files: []FileSpec{{Name: "d2data.mpq", Required: true, Why: "base game data"}, {Name: "Patch_D2.mpq", Required: true, Why: "the 1.14 patch"},
			{Name: "d2music.mpq", Why: "music"}},
		PatchSHA256: []string{hex.EncodeToString(sum[:])},
	}
}

func TestCheck(t *testing.T) {
	good := fstest.MapFS{"D2DATA.MPQ": mpq("a"), "patch_d2.mpq": mpq("p114d")}
	for name, c := range map[string]struct {
		fs      fstest.MapFS
		verdict string
		ready   bool
		missing []string
	}{
		"ok":          {good, VerdictOK, true, nil},
		"wrong build": {fstest.MapFS{"d2data.mpq": mpq("a"), "Patch_D2.mpq": mpq("other")}, VerdictWrongVersion, false, nil},
		"missing":     {fstest.MapFS{"d2data.mpq": mpq("a")}, VerdictMissing, false, []string{"Patch_D2.mpq"}},
		"damaged":     {fstest.MapFS{"d2data.mpq": {Data: []byte("nope")}, "Patch_D2.mpq": mpq("p114d")}, VerdictDamaged, false, []string{"d2data.mpq"}},
		"resurrected": {fstest.MapFS{"Diablo II Resurrected Launcher.exe": {Data: []byte("x")}}, VerdictResurrected, false, nil},
	} {
		r := Check(c.fs, tiny("p114d"))
		if r.Verdict != c.verdict || r.Ready() != c.ready {
			t.Errorf("%s: %+v", name, r)
		}
		if c.verdict == VerdictMissing || c.verdict == VerdictDamaged {
			if len(r.Problems) != 1 || r.Problems[0].Name != c.missing[0] || !strings.Contains(r.Summary, c.missing[0]) {
				t.Errorf("%s: problems %+v summary %q", name, r.Problems, r.Summary)
			}
		}
		if r.Problems == nil {
			t.Errorf("%s: problems must marshal as a list", name)
		}
	}
	if r := Check(good, tiny("p114d")); r.Version != "1.14d" || !r.Found {
		t.Errorf("%+v", r)
	}
	if r := Check(good, Tables{Files: tiny("").Files}); r.Verdict != VerdictUnconfirmed || !r.Ready() {
		t.Errorf("no pinned hash: %+v", r)
	}
	if r := Check(fstest.MapFS{}, tiny("x")); r.Found {
		t.Errorf("empty folder is not an install: %+v", r)
	}
}

// The embedded table must not drift from the setup wizard's.
func TestTablesMatchSetup(t *testing.T) {
	raw, err := os.ReadFile("../../cmd/d2dsetup/tables.json")
	if err != nil {
		t.Fatal(err)
	}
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
