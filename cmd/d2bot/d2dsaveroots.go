package main

import (
	"os"
	"runtime"

	"d2lod-bot/internal/enginesave"
)

// d2dSaveRoots are the folders the d2d backend searches for hero saves (.d2s): the Characters page, the supervisor's
// switch, the saved exp reader and the support bundle all read this one list (enginesave.Roots). ipDir is the
// instance folder (a lab d2d keeps its home in <ipDir>/d2d), dataDir the bot's data root (the packaged app's data
// folder, where d2d writes <data>/save under D2D_USER_DIR), docs the Windows Documents folder ("" when unknown).
// Release bug 0.1.5: only <ipDir>/d2d and $XDG_DATA_HOME were searched, so the Mac app's <data>/save was never found.
func d2dSaveRoots(goos string, getenv func(string) string, ipDir, dataDir, docs string) []string {
	return enginesave.Roots(enginesave.Where{GOOS: goos, Getenv: getenv, InstDir: ipDir, DataDir: dataDir, Docs: docs})
}

// d2dSaveRootsHere is d2dSaveRoots for this process.
func d2dSaveRootsHere(ipDir, dataDir string) []string {
	return d2dSaveRoots(runtime.GOOS, os.Getenv, ipDir, dataDir, enginesave.Documents())
}

// d2dHeroRoots is the search list for ONE hero's file: the folder the managed d2d writes to first (enginesave.WriteDir:
// <D2D_USER_DIR>/save, else <home>/config/d2d/save), then the save roots.
func d2dHeroRoots(home string, roots []string) []string {
	if w := enginesave.WriteDir(os.Getenv, home); w != "" {
		return enginesave.Dedupe(append([]string{w}, roots...))
	}
	return roots
}

// d2dSaveFolder is the folder a managed d2d with this home writes the hero's file to (enginesave.WriteDir): the
// save-safety repair, the rolling backup, the disk guard and classForStart read it.
func d2dSaveFolder(home string) string { return enginesave.WriteDir(os.Getenv, home) }

// dataRootOf is the bot's data root: the layout's, else --data.
func dataRootOf(o options) string {
	if o.layout.Root != "" {
		return o.layout.Root
	}
	return o.data
}
