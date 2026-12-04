package main

import (
	"path/filepath"
	"strconv"
)

// feedAuto is the -feed value that asks for the platform's default ring file.
const feedAuto = "auto"

// feedTmpfs are the systems that have a RAM-backed temp folder at a fixed path (V /dev/shm on Linux). The ring is
// written about 25 times a second, so it should not sit on a disk where one exists to avoid it.
var feedTmpfs = map[string]string{"linux": "/dev/shm"}

// defaultFeedPath is the ring file for goos. Systems without a tmpfs (macOS has none, a RAM disk is not acceptable for
// a user install; Windows) use the user's temp folder, one subfolder per uid so two users do not share a file, and
// never a path with a space (the verb takes none). U: whether a file-backed mmap is fast enough on APFS.
func defaultFeedPath(goos, tmp string, uid int) string {
	if dir, ok := feedTmpfs[goos]; ok {
		return filepath.Join(dir, "d2dview", "frames.ring")
	}
	return filepath.Join(tmp, "d2dview-"+strconv.Itoa(uid), "frames.ring")
}
