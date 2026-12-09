package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
)

// The portable folder (docs/standalone-bundle.md). Everything is relative to the folder that holds the launcher, so
// the folder can be moved or unpacked anywhere. The user's game folder is never inside it; the per-user data defaults
// to <root>/data (the portable choice) and can be moved with --data.
//
//	didle                 this launcher (Windows: didle.exe, bin/d2bot.exe, bin/d2dview.exe, d2d/d2d.exe)
//	bin/d2bot             the bot (Go, our code)
//	bin/d2dview           the video and control tap (Go, our code)
//	d2d/d2d               the fork's engine (GPL, built from a public tag)
//	d2d/overlay/excel/    the d.idle table fragments (data/overlay/didle-v1); inside d2d/ so an older launcher's update allow-list takes it
//	licenses/             third-party and GPL texts
//	SOURCE.txt            where the Corresponding Source of every binary is
//	data/                 created on first run
const (
	relBot      = "bin/d2bot"
	relTap      = "bin/d2dview"
	relD2D      = "d2d/d2d"
	relLicenses = "licenses"
	relSource   = "SOURCE.txt"
	relData     = "data"
	relOverlay  = "d2d/overlay"
)

// Layout holds the absolute paths of the bundled parts.
type Layout struct {
	Root, Bot, Tap, Daemon, Data string
	// Overlay is the d.idle fragment folder, "" when this bundle has none (a bundle from before the app ran in d.idle mode,
	// or a hand-made folder): the app then plays vanilla tables, as it did before, rather than refusing to start.
	Overlay string
}

// FindLayout checks the bundle in fsys (rooted at the bundle folder; root is its real path) and returns the paths.
// Every problem is one sentence naming the file; nothing is written.
func FindLayout(fsys fs.FS, root string) (Layout, error) {
	return FindLayoutOS(fsys, root, runtime.GOOS)
}

// hostHasModeBits: a Windows file system has no executable bit, whatever layout is being checked (tests on a Windows
// host check the Linux layout names against files that can never carry the bit).
var hostHasModeBits = runtime.GOOS != "windows"

// FindLayoutOS is FindLayout for a given OS: on Windows the three programs end in .exe and have no execute bit.
func FindLayoutOS(fsys fs.FS, root, goos string) (Layout, error) {
	sfx := exeSuffix(goos)
	at := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	l := Layout{Root: root, Bot: at(relBot + sfx), Tap: at(relTap + sfx), Daemon: at(relD2D + sfx), Data: at(relData)}
	for _, rel := range []string{relBot + sfx, relTap + sfx, relD2D + sfx} {
		fi, err := fs.Stat(fsys, rel)
		switch {
		case err != nil:
			return l, fmt.Errorf("the bundle is incomplete: %s is missing; unpack the whole folder again", rel)
		case !fi.Mode().IsRegular():
			return l, fmt.Errorf("the bundle is damaged: %s is not a file", rel)
		case goos != "windows" && hostHasModeBits && fi.Mode().Perm()&0o111 == 0:
			return l, fmt.Errorf("%s is not executable; run chmod +x on it", rel)
		}
	}
	if fi, err := fs.Stat(fsys, relOverlay+"/excel"); err == nil && fi.IsDir() {
		l.Overlay = at(relOverlay)
	}
	// the licence duty travels with the binaries: a folder without them is not a distributable bundle
	if fi, err := fs.Stat(fsys, relLicenses); err != nil || !fi.IsDir() {
		return l, fmt.Errorf("the bundle is incomplete: %s/ is missing; unpack the whole folder again", relLicenses)
	}
	if _, err := fs.Stat(fsys, relSource); err != nil {
		return l, fmt.Errorf("the bundle is incomplete: %s is missing; unpack the whole folder again", relSource)
	}
	return l, nil
}
