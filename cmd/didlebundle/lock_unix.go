//go:build unix

package main

import (
	"errors"
	"os"
	"syscall"
)

// AcquireLock takes the single-instance lock of one data root: two launchers on the same saves would corrupt them.
// The lock is an flock on a file, released by the kernel when the process dies, so a crash leaves no stale lock.
func AcquireLock(file string) (release func(), err error) {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.New("another didle is already running on this data folder (stop it first, or use --data for a second one)")
		}
		return nil, err
	}
	return func() { f.Close() }, nil
}
