package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// MaxBundlePath is the longest full path of a program or DLL the launcher accepts on Windows. The limit is MAX_PATH
// (260, 259 usable) for programs that do not opt in to long paths: V live (drill 2,
// docs/probes/bundle-windows-drill2-2026-12-01.md) d2d.exe died with 0xC0000106 STATUS_NAME_TOO_LONG at a folder of 245
// characters (d2d.exe at 257, its DLLs at 258 and more) and ran at 225 (longest DLL path 254), even with
// LongPathsEnabled=1. 255 refuses nothing that was seen to work and keeps a few characters of margin.
const MaxBundlePath = 255

// CheckBundlePath refuses a bundle folder where a program or DLL (the bin/ and d2d/ folders; licences and data are
// never loaded) would pass MaxBundlePath. It applies on Windows only (other systems have a far higher limit).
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
			if p != "." && p != "bin" && p != "d2d" && !strings.HasPrefix(p, "bin/") && !strings.HasPrefix(p, "d2d/") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasPrefix(p, "bin/") && !strings.HasPrefix(p, "d2d/") {
			return nil
		}
		if n := len(p); n > longest {
			longest, rel = n, p
		}
		return nil
	})
	if total := len(strings.TrimRight(root, `\/`)) + 1 + longest; total > MaxBundlePath {
		return fmt.Errorf("the bundle folder path is too long for Windows: %s plus %s is %d characters (the limit here is %d; the engine cannot start above 259). Unpack the bundle in a shorter folder, for example C:\\didle",
			root, filepath.FromSlash(rel), total, MaxBundlePath)
	}
	return nil
}
