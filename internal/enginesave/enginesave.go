// Package enginesave knows where d2d keeps hero saves (.d2s) on each system and layout. The launcher (cmd/didlebundle)
// and the bot (cmd/d2bot) both read this one list, so a folder the launcher knows about is never a blind spot of the bot.
package enginesave

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// UserDirEnv is the d2d environment variable that moves its user folder: saves go to <dir>/save on every system. The
// packaged app sets it to its data folder (cmd/didlebundle plan.go). V (fork components/userdir/userdir.hpp, tag
// didle-line-20261201; on macOS seen on the owner's MacBook 2026-12-07: the hero is in <data>/save).
const UserDirEnv = "D2D_USER_DIR"

// EngineDirs are the folders where d2d keeps hero saves when D2D_USER_DIR is not set, which is NOT always inside the
// bundle's data folder.
// V (fork components/userdir/userdir.hpp, read): Linux honours XDG_CONFIG_HOME (the plan points it into data/config, so
// it is not listed here), macOS uses ~/Library/Preferences/d2d, Windows uses Documents\My Games\d2d from
// SHGetKnownFolderPath with no environment override. V live on Windows 11: drill 2 found the hero in
// Documents\My Games\d2d\save. docs is that known folder ("" when unknown, see Documents); the other candidates cover a
// failed lookup and a OneDrive-redirected Documents.
func EngineDirs(goos string, getenv func(string) string, docs string) []string {
	var out []string
	add := func(base string) {
		if base != "" {
			out = append(out, filepath.Join(base, "My Games", "d2d", "save"))
		}
	}
	switch goos {
	case "windows":
		add(docs)
		if p := getenv("USERPROFILE"); p != "" {
			add(filepath.Join(p, "Documents"))
		}
		for _, v := range []string{"OneDrive", "OneDriveConsumer"} {
			if p := getenv(v); p != "" {
				add(filepath.Join(p, "Documents"))
			}
		}
	case "darwin":
		if h := getenv("HOME"); h != "" {
			out = append(out, filepath.Join(h, "Library", "Preferences", "d2d", "save"))
		}
	}
	return Dedupe(out)
}

// Where says where one bot runs: the system, its environment and folders.
type Where struct {
	GOOS    string
	Getenv  func(string) string
	InstDir string // the instance folder; a lab d2d keeps its home in <InstDir>/d2d
	DataDir string // the bot's data root (D2BOT_DATA; the packaged app's data folder)
	Docs    string // Windows Documents known folder, "" when unknown (Documents)
}

// Roots are the folders a save search walks (a few levels down) for the .d2s files the running d2d reads.
//
// With D2D_USER_DIR set, d2d reads <dir>/save and nothing else, so that is the only root: a hero in an older folder
// (Documents\My Games\d2d, ~/Library/Preferences/d2d, <data>/config/d2d/save) cannot be loaded by this d2d and must not
// be offered (the launcher calls those "legacy" and refuses to start over them, cmd/didlebundle HasLegacySave).
// Without it, every place d2d may use: the lab instance home, the data folder layouts (save, config/d2d/save,
// instances/*/d2d), $XDG_CONFIG_HOME/d2d/save, $XDG_DATA_HOME and the per-system engine folders (EngineDirs).
func Roots(w Where) []string {
	get := w.Getenv
	if get == nil {
		get = func(string) string { return "" }
	}
	if u := get(UserDirEnv); u != "" {
		return []string{filepath.Join(u, "save")}
	}
	var out []string
	add := func(p string) {
		if p != "" {
			out = append(out, p)
		}
	}
	if w.InstDir != "" {
		add(filepath.Join(w.InstDir, "d2d"))
	}
	if w.DataDir != "" {
		add(filepath.Join(w.DataDir, "save"))
		add(filepath.Join(w.DataDir, "config", "d2d", "save"))
		m, _ := filepath.Glob(filepath.Join(w.DataDir, "instances", "*", "d2d"))
		out = append(out, m...)
	}
	if x := get("XDG_CONFIG_HOME"); x != "" {
		add(filepath.Join(x, "d2d", "save"))
	}
	add(get("XDG_DATA_HOME"))
	out = append(out, EngineDirs(w.GOOS, get, w.Docs)...)
	return Dedupe(out)
}

// WriteDir is the folder a d2d started with home as its HOME writes saves to: <D2D_USER_DIR>/save when that is set,
// else <home>/config/d2d/save (the managed d2d's XDG config folder, cmd/d2bot classForStart). "" without either.
func WriteDir(getenv func(string) string, home string) string {
	if getenv != nil {
		if u := getenv(UserDirEnv); u != "" {
			return filepath.Join(u, "save")
		}
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, "config", "d2d", "save")
}

// MaxDepth is how many folder levels below a root a search looks.
const MaxDepth = 5

// Find is the first folder (roots in order, each walked MaxDepth levels down) that holds <name>.d2s; "" when none does.
// The name is compared without regard to case.
func Find(roots []string, name string) string {
	if name == "" {
		return ""
	}
	want := strings.ToLower(name) + ".d2s"
	for _, root := range roots {
		found := ""
		Walk(root, func(dir, file string) bool {
			if strings.ToLower(file) == want {
				found = dir
				return false
			}
			return true
		})
		if found != "" {
			return found
		}
	}
	return ""
}

// Walk calls fn(dir, file) for every *.d2s file under root, at most MaxDepth levels down, until fn returns false.
// Hidden files (backups and temporaries start with a dot) are skipped; a missing root is no error.
func Walk(root string, fn func(dir, file string) bool) {
	if root == "" {
		return
	}
	base := strings.Count(filepath.Clean(root), string(filepath.Separator))
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.Count(p, string(filepath.Separator))-base > MaxDepth {
				return fs.SkipDir
			}
			return nil
		}
		n := d.Name()
		if strings.HasSuffix(strings.ToLower(n), ".d2s") && !strings.HasPrefix(n, ".") {
			if !fn(filepath.Dir(p), n) {
				return filepath.SkipAll
			}
		}
		return nil
	})
}

// Dedupe drops repeated folders (compared without regard to case), keeping the first.
func Dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if k := strings.ToLower(filepath.Clean(s)); !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	return out
}

// HasSave tells whether one of dirs holds <name>.d2s (directly, not below). The name is compared without regard to case
// (Windows file names are, and a hero "zapp" over "Zapp" would overwrite it just the same).
func HasSave(dirs []string, name string) bool {
	want := strings.ToLower(name) + ".d2s"
	for _, d := range dirs {
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if !e.IsDir() && strings.ToLower(e.Name()) == want {
				return true
			}
		}
	}
	return false
}
