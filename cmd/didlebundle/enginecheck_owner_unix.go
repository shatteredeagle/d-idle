//go:build !windows

package main

import (
	"fmt"
	"os"
	"syscall"
)

// checkSocketOwner refuses a run directory that another user owns: a private mode does not help when the owner is
// someone else who can chmod it back.
func checkSocketOwner(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return fmt.Errorf("socket directory %s belongs to user id %d, not to you; refusing to start", dir, st.Uid)
	}
	return nil
}
