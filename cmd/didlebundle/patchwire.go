package main

import (
	"fmt"
	"path/filepath"
)

// PatchFileName is the name the installer keeps: d2d also looks for exactly this name next to the MPQs (V, fork
// components/game/gamedata/gamedata_load.hpp and tools/drlg-dump), and we point it there explicitly anyway.
const PatchFileName = "LODPatch_114d.exe"

// PatchDir is where a downloaded patch lives: inside the bundle's data folder, never in the user's game folder.
func PatchDir(data string) string { return filepath.Join(data, "patch") }

// PatchPath is the installer's path in that folder.
func PatchPath(data string) string { return filepath.Join(PatchDir(data), PatchFileName) }

// PatchEnv is the environment variable d2d reads as its patch layer. V: fork apps/d2d/main.cpp (around line 1785)
// takes $D2_PATCH_INSTALLER, else `patch =` from its config, and an explicit layer wins over the install's own
// patch_d2.mpq; the file is opened as an MPQ appended to the installer stub (components/mpq/mpq.hpp). U: that the
// d2d child started by d2bot --managed inherits the launcher's environment; a dry run prints it.
const PatchEnv = "D2_PATCH_INSTALLER"

// ManualPatchMessage is what the user sees when the download fails or is not offered: the vendor address and the
// fingerprint to check, nothing else (no mirror).
func ManualPatchMessage(s PatchSource, data string) string {
	return fmt.Sprintf("To get the patch yourself, download %s (%d bytes, SHA-256 %s) and save it as %s. The launcher then uses it by itself.",
		s.URL, s.Size, s.SHA256, PatchPath(data))
}
