package main

import (
	"os"
	"path/filepath"
	"strings"
)

// EngineSaveDirs are the folders where d2d keeps hero saves, which is NOT always inside the bundle's data folder.
// V (fork components/userdir/userdir.hpp, read): Linux honours XDG_CONFIG_HOME (the plan points it into data/config, so
// HasSave already covers it), macOS uses ~/Library/Preferences/d2d, Windows uses Documents\My Games\d2d from
// SHGetKnownFolderPath with no environment override. V live on Windows 11: drill 2 found the hero in
// Documents\My Games\d2d\save. docs is that known folder ("" when unknown); the other candidates cover a failed lookup
// and a OneDrive-redirected Documents. A fork change that honoured an environment variable on Windows would let the
// bundle be self-contained (request, not done).
func EngineSaveDirs(goos string, getenv func(string) string, docs string) []string {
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
	return dedupe(out)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if k := strings.ToLower(s); !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	return out
}

// HasEngineSave tells whether one of dirs holds <name>.d2s. The name is compared without regard to case (Windows file
// names are, and a hero "zapp" over "Zapp" would overwrite it just the same).
func HasEngineSave(dirs []string, name string) bool {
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
