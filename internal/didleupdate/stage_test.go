package didleupdate

import (
	"archive/tar"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stageFixture(t *testing.T, version string) (bundle, archive string, m Manifest, a Asset) {
	t.Helper()
	bundle = t.TempDir()
	archive = filepath.Join(t.TempDir(), "didle-"+version+"-linux-x86_64.tar.gz")
	w := "didle-" + version + "/"
	es := []ent{{name: w, typ: tar.TypeDir}, {name: w + "VERSION", body: version + "\n"}, {name: w + "bin/", typ: tar.TypeDir}, {name: w + "bin/d2bot", body: "x", mode: 0o755}}
	if err := os.WriteFile(archive, mkTar(t, es), 0o644); err != nil {
		t.Fatal(err)
	}
	a = Asset{OS: "linux", Arch: "x86_64", Name: filepath.Base(archive), Size: 100, UnpackedSize: 100}
	m = Manifest{Version: version, Seq: 7, Assets: []Asset{a}}
	return
}

var sha64 = strings.Repeat("ab", 32)

func TestStageHappy(t *testing.T) {
	bundle, ar, m, a := stageFixture(t, "0.2.0")
	var validated string
	err := Stage(bundle, m, sha64, ar, a, StageOptions{Validate: func(d string) error { validated = d; return nil }})
	if err != nil {
		t.Fatal(err)
	}
	if validated != StagePath(bundle, "new") {
		t.Errorf("validate ran on %q", validated)
	}
	r, err := ReadReady(bundle)
	if err != nil || r.Version != "0.2.0" || r.Seq != 7 || r.Asset != a.Name || r.ManifestSHA256 != sha64 {
		t.Fatalf("ready = %+v, %v", r, err)
	}
	if _, err := os.Stat(StagePath(bundle, "new", "bin", "d2bot")); err != nil {
		t.Error(err)
	}
	if err := WipeIncomplete(bundle); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(StagePath(bundle, "new")); err != nil {
		t.Error("a complete stage was wiped")
	}
}

func TestStageFailuresLeaveNoReady(t *testing.T) {
	bundle, ar, m, a := stageFixture(t, "0.2.0")
	bad := m
	bad.Version = "0.3.0" // VERSION file says 0.2.0
	for name, run := range map[string]func() error{
		"version-mismatch": func() error { return Stage(bundle, bad, sha64, ar, a, StageOptions{}) },
		"validate-fails": func() error {
			return Stage(bundle, m, sha64, ar, a, StageOptions{Validate: func(string) error { return errors.New("no didle") }})
		},
		"unknown-type": func() error { b := a; b.Name = "x.rar"; return Stage(bundle, m, sha64, ar, b, StageOptions{}) },
		"caps":         func() error { return Stage(bundle, m, sha64, ar, a, StageOptions{Limits: Limits{MaxEntries: 1, MaxFile: 1, MaxTotal: 1, MaxPath: 10}}) },
	} {
		if err := run(); err == nil {
			t.Errorf("%s: no error", name)
		}
		if _, err := os.Stat(StagePath(bundle, ReadyName)); !os.IsNotExist(err) {
			t.Errorf("%s: READY.json present", name)
		}
		if _, err := os.Stat(StagePath(bundle, "new")); !os.IsNotExist(err) {
			t.Errorf("%s: new/ left", name)
		}
	}
}

func TestStageNoSpace(t *testing.T) {
	bundle, ar, m, a := stageFixture(t, "0.2.0")
	old := freeBytes
	freeBytes = func(string) (uint64, error) { return 100, nil }
	defer func() { freeBytes = old }()
	err := Stage(bundle, m, sha64, ar, a, StageOptions{})
	if !errors.Is(err, ErrNoSpace) {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(StagePath(bundle, "new")); !os.IsNotExist(err) {
		t.Error("new/ written despite no space")
	}
}

func TestCheckSpaceFactor(t *testing.T) {
	old := freeBytes
	defer func() { freeBytes = old }()
	freeBytes = func(string) (uint64, error) { return 1199, nil }
	if err := CheckSpace(".", 500, 500); !errors.Is(err, ErrNoSpace) {
		t.Errorf("1199 < 1200 accepted: %v", err)
	}
	freeBytes = func(string) (uint64, error) { return 1200, nil }
	if err := CheckSpace(".", 500, 500); err != nil {
		t.Error(err)
	}
}

func TestFreeBytesReal(t *testing.T) {
	n, err := FreeBytes(t.TempDir())
	if err != nil || n == 0 {
		t.Fatalf("FreeBytes = %d, %v", n, err)
	}
}

func TestWipeIncomplete(t *testing.T) {
	bundle := t.TempDir()
	os.MkdirAll(StagePath(bundle, "new", "bin"), 0o755)
	os.MkdirAll(StagePath(bundle, "dl"), 0o755)
	os.WriteFile(StagePath(bundle, "dl", "a.part"), nil, 0o644)
	os.WriteFile(StagePath(bundle, "dl", "a.zip"), nil, 0o644)
	os.WriteFile(StagePath(bundle, ReadyName), []byte("{broken"), 0o644)
	if err := WipeIncomplete(bundle); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"new", ReadyName, "dl/a.part"} {
		if _, err := os.Stat(StagePath(bundle, p)); !os.IsNotExist(err) {
			t.Errorf("%s survived", p)
		}
	}
	if _, err := os.Stat(StagePath(bundle, "dl", "a.zip")); err != nil {
		t.Error("verified download wiped")
	}
}

func TestWipeIncompleteRespectsJournal(t *testing.T) {
	bundle := t.TempDir()
	os.MkdirAll(StagePath(bundle, "new"), 0o755)
	os.WriteFile(StagePath(bundle, journalName), []byte("{}"), 0o644)
	if err := WipeIncomplete(bundle); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(StagePath(bundle, "new")); err != nil {
		t.Error("new/ wiped under a journal")
	}
	bundle2, ar, m, a := stageFixture(t, "0.2.0")
	os.MkdirAll(StagePath(bundle2), 0o755)
	os.WriteFile(StagePath(bundle2, journalName), []byte("{}"), 0o644)
	if err := Stage(bundle2, m, sha64, ar, a, StageOptions{}); err == nil {
		t.Error("Stage ran under a journal")
	}
}

func TestReadReadyStrict(t *testing.T) {
	bundle := t.TempDir()
	os.MkdirAll(StagePath(bundle), 0o755)
	for name, body := range map[string]string{
		"unknown":    `{"version":"1.0.0","seq":1,"asset":"a","manifest_sha256":"` + sha64 + `","x":1}`,
		"trailing":   `{"version":"1.0.0","seq":1,"asset":"a","manifest_sha256":"` + sha64 + `"}{}`,
		"incomplete": `{"version":"1.0.0"}`,
	} {
		os.WriteFile(StagePath(bundle, ReadyName), []byte(body), 0o644)
		if _, err := ReadReady(bundle); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestStageZip(t *testing.T) {
	bundle := t.TempDir()
	ar := filepath.Join(t.TempDir(), "didle-0.2.0-windows-x86_64.zip")
	os.WriteFile(ar, mkZip(t, []ent{{name: "didle-0.2.0/VERSION", body: "0.2.0\r\n"}, {name: "didle-0.2.0/didle.exe", body: "MZ"}}), 0o644)
	a := Asset{Name: filepath.Base(ar), Size: 10, UnpackedSize: 10}
	if err := Stage(bundle, Manifest{Version: "0.2.0", Seq: 1}, sha64, ar, a, StageOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadReady(bundle); err != nil {
		t.Fatal(err)
	}
}
