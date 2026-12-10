package effcfg

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureTree writes a tiny module shaped like the repo: the three ship roots, a package with an embedded data file,
// a test file, a doc and the extra shipped files.
func fixtureTree(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go tool")
	}
	dir := t.TempDir()
	w := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w("go.mod", "module d2lod-bot\n\ngo 1.21\n")
	w("cmd/d2bot/main.go", "package main\n\nimport _ \"d2lod-bot/internal/boss\"\n\nfunc main() {}\n")
	w("cmd/didlebundle/main.go", "package main\n\nfunc main() {}\n")
	w("cmd/d2dview/main.go", "package main\n\nfunc main() {}\n")
	w("internal/boss/boss.go", "package boss\n\nimport _ \"embed\"\n\n//go:embed encounters.json\nvar B []byte\n")
	w("internal/boss/encounters.json", `{"a":1}`)
	w("internal/boss/boss_test.go", "package boss\n")
	w("internal/unshipped/u.go", "package unshipped\n")
	w("data/overlay/didle-v1/x.json", "{}")
	w("release/features.json", "{}")
	w("release/fork-pins.json", "{}")
	w("docs/a.md", "doc")
	return dir
}

func digestOf(t *testing.T, dir string) ShipDigest {
	t.Helper()
	files, err := ShipManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	return DigestOf(files)
}

func TestShipDigestStable(t *testing.T) {
	dir := fixtureTree(t)
	a, b := digestOf(t, dir), digestOf(t, dir)
	if a.Ship != b.Ship || a.Ship == "" {
		t.Fatalf("digest differs between runs: %q %q", a.Ship, b.Ship)
	}
	for _, f := range a.Files {
		if filepath.IsAbs(f.Path) || strings.Contains(f.Path, dir) {
			t.Errorf("host path in manifest: %s", f.Path)
		}
	}
	if _, ok := a.Packages["internal/unshipped"]; ok {
		t.Error("a package outside the closure is listed")
	}
}

func TestShipDigestChanges(t *testing.T) {
	cases := []struct {
		name, file, body string
		moves            bool
		pkg              string
	}{
		{"go file", "internal/boss/boss.go", "package boss\n\nimport _ \"embed\"\n\n//go:embed encounters.json\nvar B []byte // x\n", true, "internal/boss"},
		{"embedded data", "internal/boss/encounters.json", `{"a":2}`, true, "internal/boss"},
		{"overlay", "data/overlay/didle-v1/x.json", `{"k":1}`, true, "(extra)"},
		{"test file", "internal/boss/boss_test.go", "package boss\n\n// edit\n", false, ""},
		{"doc", "docs/a.md", "changed", false, ""},
		{"unshipped package", "internal/unshipped/u.go", "package unshipped\n\nvar X int\n", false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixtureTree(t)
			before := digestOf(t, dir)
			if err := os.WriteFile(filepath.Join(dir, c.file), []byte(c.body), 0o644); err != nil {
				t.Fatal(err)
			}
			after := digestOf(t, dir)
			if (before.Ship != after.Ship) != c.moves {
				t.Fatalf("digest moved=%v, want %v", before.Ship != after.Ship, c.moves)
			}
			if c.moves && before.Packages[c.pkg] == after.Packages[c.pkg] {
				t.Errorf("package %s did not change", c.pkg)
			}
			if c.moves {
				d := ShipDiff(before.Files, after.Files)
				if len(d) != 1 || !strings.HasSuffix(d[0], c.file) {
					t.Errorf("diff = %v", d)
				}
			}
		})
	}
}

func TestWarningsNotHashed(t *testing.T) {
	c := Config{Mode: "app"}
	h := c.hash()
	c.Warnings = []string{"D2BOT_RUN is set"}
	if c.hash() != h {
		t.Fatal("warnings change the config hash")
	}
}
