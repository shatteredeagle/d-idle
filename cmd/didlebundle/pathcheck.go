package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// MaxBundlePath is the longest full path of a bundled file the launcher accepts on Windows. The limit is MAX_PATH
// (260) for programs that do not opt in to long paths: V live (drill 2, docs/probes/bundle-windows-drill2-2026-12-01.md)
// d2d.exe died with 0xC0000106 STATUS_NAME_TOO_LONG at a folder of 245 characters (its DLL at 258) and ran at 225
// (longest file 248), even with LongPathsEnabled=1. 240 leaves room for a file name of a later bundle.
const MaxBundlePath = 240

// CheckBundlePath refuses a bundle folder whose longest bundled file would pass MaxBundlePath. It applies on Windows only
// (other systems have a far higher limit). The data folder is skipped: nothing in it is loaded by the engine.
func CheckBundlePath(fsys fs.FS, root, goos string) error {
	if goos != "windows" {
		return nil
	}
	longest, rel := 0, ""
	_ = fs.WalkDir(fsys, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if p == "data" {
				return fs.SkipDir
			}
			return nil
		}
		if n := len(p); n > longest {
			longest, rel = n, p
		}
		return nil
	})
	if total := len(strings.TrimRight(root, `\/`)) + 1 + longest; total > MaxBundlePath {
		return fmt.Errorf("the bundle folder path is too long for Windows: %s plus %s is %d characters (the limit here is %d, the engine cannot start above about 259). Unpack the bundle in a shorter folder, for example C:\\didle",
			root, filepath.FromSlash(rel), total, MaxBundlePath)
	}
	return nil
}
