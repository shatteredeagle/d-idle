package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// PatchVerified tells whether the data folder holds the pinned patch installer (its SHA-256 equals src's). Only then does
// a Patch_D2.mpq that is not 1.14d count as launchable: d2d reads the installer as its patch layer (patchwire.go; V live,
// drill 2: with the installer the engine loaded the game and logged "1.14d patch installer"), so the folder's own
// Patch_D2.mpq no longer decides the version. A file that is there but is not the pinned one does not count.
func PatchVerified(data string, src PatchSource) bool {
	if src.SHA256 == "" {
		return false
	}
	f, err := os.Open(PatchPath(data))
	if err != nil {
		return false
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		return false
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, MaxPatchBytes)); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == src.SHA256
}
