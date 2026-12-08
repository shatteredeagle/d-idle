package main

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/enginesave"
	"d2lod-bot/internal/paths"
)

func saveFile(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".d2s"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Release bug 0.1.5 (owner's MacBook): the Characters page said "No saves yet" with a hero in <data>/save, because the
// d2d backend searched only <instance>/d2d and $XDG_DATA_HOME. Each layout d2d is known to use, for a Paladin- and a
// Sorceress-named hero (names only): the Characters desk lists the hero, the saved exp reader finds its file.
func TestD2DSaveRootsEachLayout(t *testing.T) {
	type rig struct {
		goos, docs, data string
		inst             paths.Instance
		env              map[string]string
		want             string // the folder that must be listed
	}
	layouts := []struct {
		name string
		make func(t *testing.T, b, hero string) rig
	}{
		{"mac bundle: data/save, data/instances/main, no d2d folder", func(t *testing.T, b, hero string) rig {
			data := filepath.Join(b, "Library", "Application Support", "d.idle", "bundle", "data")
			l := paths.Layout{Root: data}
			inst := l.MustInstance("main")
			os.MkdirAll(inst.State(), 0o755)
			os.MkdirAll(filepath.Join(data, "config"), 0o755)
			saveFile(t, filepath.Join(data, "save"), hero)
			env := map[string]string{enginesave.UserDirEnv: data, "HOME": b, "XDG_CONFIG_HOME": filepath.Join(data, "config"), "XDG_DATA_HOME": filepath.Join(data, "share")}
			return rig{goos: "darwin", data: data, inst: inst, env: env, want: filepath.Join(data, "save")}
		}},
		{"linux: data/config/d2d/save", func(t *testing.T, b, hero string) rig {
			data := filepath.Join(b, "data")
			inst := paths.Layout{Root: data}.MustInstance("main")
			saveFile(t, filepath.Join(data, "config", "d2d", "save"), hero)
			return rig{goos: "linux", data: data, inst: inst, env: map[string]string{"XDG_CONFIG_HOME": filepath.Join(data, "config")}, want: filepath.Join(data, "config", "d2d", "save")}
		}},
		{"windows: Documents/My Games/d2d/save", func(t *testing.T, b, hero string) rig {
			data := filepath.Join(b, "data")
			inst := paths.Layout{Root: data}.MustInstance("main")
			docs := filepath.Join(b, "Documents")
			saveFile(t, filepath.Join(docs, "My Games", "d2d", "save"), hero)
			return rig{goos: "windows", docs: docs, data: data, inst: inst, env: map[string]string{}, want: filepath.Join(docs, "My Games", "d2d", "save")}
		}},
		{"lab instance: <inst>/d2d/config/d2d/save", func(t *testing.T, b, hero string) rig {
			inst := paths.Layout{Root: b}.MustInstance("i3")
			saveFile(t, filepath.Join(inst.Dir(), "d2d", "config", "d2d", "save"), hero)
			return rig{goos: "linux", data: b, inst: inst, env: map[string]string{}, want: filepath.Join(inst.Dir(), "d2d", "config", "d2d", "save")}
		}},
	}
	for _, hero := range []string{"Doofer", "Zappy"} { // a Paladin and a Sorceress
		for _, lay := range layouts {
			t.Run(hero+"/"+lay.name, func(t *testing.T) {
				r := lay.make(t, t.TempDir(), hero)
				for k, v := range r.env {
					t.Setenv(k, v)
				}
				for _, k := range []string{enginesave.UserDirEnv, "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
					if _, ok := r.env[k]; !ok {
						t.Setenv(k, "")
					}
				}
				get := func(k string) string { return r.env[k] }
				roots := d2dSaveRoots(r.goos, get, r.inst.Dir(), r.data, r.docs)
				active := func() string { return hero }
				if got := saveFolder(roots, active)(); got != r.want {
					t.Fatalf("save folder %q, want %q (roots %v)", got, r.want, roots)
				}
				desk := charactersDesk(r.inst, active, saveFolder(roots, active), nil, nil)
				v, no := desk.List()
				if no != nil {
					t.Fatalf("list refused: %v", no)
				}
				lv := v.(charsel.ListView)
				if len(lv.Characters) != 1 || lv.Characters[0].Name != hero {
					t.Fatalf("list %+v", lv.Characters)
				}
				dir := d2dSaveDir(d2dHeroRoots(filepath.Join(r.inst.Dir(), "d2d"), roots), active, 0, time.Now)
				if got := dir(); got != r.want {
					t.Fatalf("saved exp folder %q, want %q", got, r.want)
				}
			})
		}
	}
}

// Two folders with different hero counts: the active hero's folder wins; without an active hero, the fuller one.
func TestD2DSaveRootsActiveFolderWins(t *testing.T) {
	for _, hero := range []string{"Doofer", "Zappy"} {
		b := t.TempDir()
		data := filepath.Join(b, "data")
		inst := paths.Layout{Root: data}.MustInstance("main")
		few := filepath.Join(data, "save")
		many := filepath.Join(data, "config", "d2d", "save")
		saveFile(t, few, hero)
		for _, n := range []string{"Alpha", "Beta", "Gamma"} {
			saveFile(t, many, n)
		}
		env := map[string]string{"XDG_CONFIG_HOME": filepath.Join(data, "config")}
		roots := d2dSaveRoots("linux", func(k string) string { return env[k] }, inst.Dir(), data, "")
		if got := saveFolder(roots, func() string { return hero })(); got != few {
			t.Errorf("%s: active hero's folder %q, want %q", hero, got, few)
		}
		if got := saveFolder(roots, func() string { return "" })(); got != many {
			t.Errorf("%s: no active hero: %q, want the fuller %q", hero, got, many)
		}
	}
}

// No save anywhere: the list is still no_save_dir (the page shows the retry, never the Setup page).
func TestD2DSaveRootsNothingFound(t *testing.T) {
	for _, hero := range []string{"Doofer", "Zappy"} {
		b := t.TempDir()
		data := filepath.Join(b, "data")
		inst := paths.Layout{Root: data}.MustInstance("main")
		os.MkdirAll(inst.State(), 0o755)
		env := map[string]string{"HOME": b}
		roots := d2dSaveRoots("darwin", func(k string) string { return env[k] }, inst.Dir(), data, "")
		active := func() string { return hero }
		if _, no := charactersDesk(inst, active, saveFolder(roots, active), nil, nil).List(); no == nil || no.Code != "no_save_dir" {
			t.Fatalf("%s: want no_save_dir, got %v", hero, no)
		}
	}
}

// The packaged app's d2d writes <D2D_USER_DIR>/save: the save-safety folder and classForStart follow it, so a restart
// after a crash loads the hero instead of creating a new one over it.
func TestD2DSaveFolderFollowsUserDir(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, hero := range []string{"Doofer", "Zappy"} {
		data := t.TempDir()
		home := filepath.Join(data, "instances", "main", "d2d")
		t.Setenv(enginesave.UserDirEnv, data)
		if got := d2dSaveFolder(home); got != filepath.Join(data, "save") {
			t.Fatalf("save folder %q", got)
		}
		if c := classForStart(3, home, hero, log); c != 3 {
			t.Fatalf("%s: no save yet must create (class %d)", hero, c)
		}
		saveFile(t, filepath.Join(data, "save"), hero)
		if c := classForStart(3, home, hero, log); c != -1 {
			t.Fatalf("%s: a save in <data>/save must be loaded, class %d", hero, c)
		}
		t.Setenv(enginesave.UserDirEnv, "")
		if got := d2dSaveFolder(home); got != filepath.Join(home, "config", "d2d", "save") {
			t.Fatalf("lab save folder %q", got)
		}
	}
}
