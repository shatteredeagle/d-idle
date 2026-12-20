package main

import (
	"fmt"
	"os"
	"runtime"
)

// EnsureSocketDir creates the directory that holds the d2d control sockets (RunDir) and fails closed when it is not
// private: another user who can enter it can dial the sockets, and the control channel has no authentication
// (docs/probes/dx-shipcheck.md). MkdirAll leaves an existing directory alone, so a wider one made earlier (a shared
// /tmp name taken before the first start) is refused, not reused. Windows has no mode bits; its per-user %TEMP% is the
// guard there. Not yet called from the launcher: wiring it into the start path is the follow-up card in the probe doc.
func EnsureSocketDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return CheckSocketDir(dir)
}

// CheckSocketDir is the read-only half: dir must be a real directory (not a symlink) with no group or other bits.
func CheckSocketDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("socket directory %s is not a directory (a symlink or a file); refusing to start", dir)
	}
	if runtime.GOOS == "windows" {
		return nil
	}
	if m := fi.Mode().Perm(); m&0o077 != 0 {
		return fmt.Errorf("socket directory %s has mode %04o: other users could reach the control socket; run chmod 700 on it or remove it, then start again", dir, m)
	}
	return nil
}
