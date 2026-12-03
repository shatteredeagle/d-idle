package main

import (
	"os"
	"path/filepath"
)

// lockHeld probes the single-instance lock of a data folder: true when some launcher holds it. It never creates the
// lock file (status must not create the folder) and releases the lock at once when it got it. An unreadable lock
// file counts as held, so a doubtful answer never starts a second launcher on the same saves.
func lockHeld(dataDir string) bool {
	file := filepath.Join(dataDir, "didle.lock")
	if _, err := os.Stat(file); err != nil {
		return !os.IsNotExist(err)
	}
	release, err := AcquireLock(file)
	if err != nil {
		return true
	}
	release()
	return false
}
