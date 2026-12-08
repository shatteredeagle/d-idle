package enginesave

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func touch(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEngineDirs(t *testing.T) {
	get := envOf(map[string]string{"USERPROFILE": `C:\home\u`, "OneDrive": `C:\home\u\OneDrive`})
	got := EngineDirs("windows", get, `D:\Docs`)
	want := []string{
		filepath.Join(`D:\Docs`, "My Games", "d2d", "save"),
		filepath.Join(`C:\home\u`, "Documents", "My Games", "d2d", "save"),
		filepath.Join(`C:\home\u\OneDrive`, "Documents", "My Games", "d2d", "save"),
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("windows dirs %v", got)
	}
	if d := EngineDirs("linux", get, ""); len(d) != 0 {
		t.Errorf("linux keeps its saves in the data folder, got %v", d)
	}
	if d := EngineDirs("darwin", func(string) string { return "/mac/u" }, ""); len(d) != 1 || !strings.HasSuffix(d[0], filepath.Join("Preferences", "d2d", "save")) {
		t.Errorf("darwin dirs %v", d)
	}
}

func TestHasSave(t *testing.T) {
	d := t.TempDir()
	if HasSave([]string{d, filepath.Join(d, "nope")}, "Zapp") {
		t.Fatal("empty folder")
	}
	touch(t, filepath.Join(d, "Zapp.d2s"))
	touch(t, filepath.Join(d, "Other.key"))
	if !HasSave([]string{d}, "Zapp") || !HasSave([]string{d}, "zapp") {
		t.Fatal("saved hero not found (case must not matter)")
	}
	if HasSave([]string{d}, "Other") {
		t.Fatal("a .key file is not a save")
	}
}

// Each layout d2d is known to use, for a Paladin- and a Sorceress-named hero: Roots must reach the folder and Find
// must name it.
func TestRootsFindEachLayout(t *testing.T) {
	for _, hero := range []string{"Doofer", "Zappy"} { // a Paladin and a Sorceress name; only the name matters here
		t.Run(hero, func(t *testing.T) {
			cases := []struct {
				name string
				goos string
				make func(base string) (Where, string) // the bot's whereabouts and the folder that holds the hero
			}{
				{"mac bundle: D2D_USER_DIR=<data>, no d2d folder", "darwin", func(b string) (Where, string) {
					data := filepath.Join(b, "Application Support", "d.idle", "bundle", "data")
					inst := filepath.Join(data, "instances", "main")
					os.MkdirAll(filepath.Join(inst, "state"), 0o755)
					touch(t, filepath.Join(data, "save", hero+".d2s"))
					env := map[string]string{UserDirEnv: data, "HOME": filepath.Join(b, "home"), "XDG_CONFIG_HOME": filepath.Join(data, "config")}
					return Where{GOOS: "darwin", Getenv: envOf(env), InstDir: inst, DataDir: data}, filepath.Join(data, "save")
				}},
				{"mac bundle without D2D_USER_DIR: data/save still reached", "darwin", func(b string) (Where, string) {
					data := filepath.Join(b, "data")
					touch(t, filepath.Join(data, "save", hero+".d2s"))
					return Where{GOOS: "darwin", Getenv: envOf(map[string]string{"HOME": b}), InstDir: filepath.Join(data, "instances", "main"), DataDir: data}, filepath.Join(data, "save")
				}},
				{"mac engine folder ~/Library/Preferences/d2d/save", "darwin", func(b string) (Where, string) {
					dir := filepath.Join(b, "Library", "Preferences", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "darwin", Getenv: envOf(map[string]string{"HOME": b}), DataDir: filepath.Join(b, "data")}, dir
				}},
				{"linux: XDG_CONFIG_HOME=<data>/config", "linux", func(b string) (Where, string) {
					data := filepath.Join(b, "data")
					dir := filepath.Join(data, "config", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "linux", Getenv: envOf(map[string]string{"XDG_CONFIG_HOME": filepath.Join(data, "config")}), DataDir: data}, dir
				}},
				{"linux: XDG_CONFIG_HOME elsewhere", "linux", func(b string) (Where, string) {
					dir := filepath.Join(b, "cfg", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "linux", Getenv: envOf(map[string]string{"XDG_CONFIG_HOME": filepath.Join(b, "cfg")})}, dir
				}},
				{"windows: Documents/My Games/d2d/save", "windows", func(b string) (Where, string) {
					dir := filepath.Join(b, "Docs", "My Games", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "windows", Getenv: envOf(nil), DataDir: filepath.Join(b, "data"), Docs: filepath.Join(b, "Docs")}, dir
				}},
				{"windows: USERPROFILE Documents when the known folder failed", "windows", func(b string) (Where, string) {
					dir := filepath.Join(b, "u", "Documents", "My Games", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "windows", Getenv: envOf(map[string]string{"USERPROFILE": filepath.Join(b, "u")})}, dir
				}},
				{"lab instance: <inst>/d2d/config/d2d/save", "linux", func(b string) (Where, string) {
					inst := filepath.Join(b, "instances", "i3")
					dir := filepath.Join(inst, "d2d", "config", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "linux", Getenv: envOf(nil), InstDir: inst}, dir
				}},
				{"data/instances/*/d2d from another instance", "linux", func(b string) (Where, string) {
					data := filepath.Join(b, "data")
					dir := filepath.Join(data, "instances", "main", "d2d", "config", "d2d", "save")
					touch(t, filepath.Join(dir, hero+".d2s"))
					return Where{GOOS: "linux", Getenv: envOf(nil), DataDir: data, InstDir: filepath.Join(data, "instances", "other")}, dir
				}},
			}
			for _, c := range cases {
				w, want := c.make(t.TempDir())
				if got := Find(Roots(w), hero); got != want {
					t.Errorf("%s: Find = %q, want %q (roots %v)", c.name, got, want, Roots(w))
				}
				if got := Find(Roots(w), strings.ToLower(hero)); got != want {
					t.Errorf("%s: Find ignores case: got %q", c.name, got)
				}
				if got := Find(Roots(w), "Nobody"); got != "" {
					t.Errorf("%s: a hero with no file found in %q", c.name, got)
				}
			}
		})
	}
}

// With D2D_USER_DIR set, d2d reads only <dir>/save: a hero in an older folder cannot be loaded and is not offered.
func TestRootsUserDirOnly(t *testing.T) {
	b := t.TempDir()
	data := filepath.Join(b, "data")
	touch(t, filepath.Join(b, "Docs", "My Games", "d2d", "save", "Old.d2s"))
	touch(t, filepath.Join(data, "config", "d2d", "save", "Old2.d2s"))
	w := Where{GOOS: "windows", Getenv: envOf(map[string]string{UserDirEnv: data}), DataDir: data, Docs: filepath.Join(b, "Docs")}
	r := Roots(w)
	if len(r) != 1 || r[0] != filepath.Join(data, "save") {
		t.Fatalf("roots %v", r)
	}
	if Find(r, "Old") != "" || Find(r, "Old2") != "" {
		t.Fatal("a legacy hero was offered")
	}
}

func TestWriteDir(t *testing.T) {
	if got := WriteDir(envOf(map[string]string{UserDirEnv: "/d"}), "/h"); got != filepath.Join("/d", "save") {
		t.Errorf("user dir: %q", got)
	}
	if got := WriteDir(envOf(nil), "/h"); got != filepath.Join("/h", "config", "d2d", "save") {
		t.Errorf("home: %q", got)
	}
	if got := WriteDir(nil, ""); got != "" {
		t.Errorf("nothing: %q", got)
	}
}

func TestWalkDepthAndHidden(t *testing.T) {
	b := t.TempDir()
	touch(t, filepath.Join(b, "1", "2", "3", "4", "5", "Deep.d2s"))
	touch(t, filepath.Join(b, "1", "2", "3", "4", "5", "6", "TooDeep.d2s"))
	touch(t, filepath.Join(b, "s", ".Tmp.d2s"))
	var got []string
	Walk(b, func(_, f string) bool { got = append(got, f); return true })
	if strings.Join(got, ",") != "Deep.d2s" {
		t.Fatalf("walk %v", got)
	}
}
