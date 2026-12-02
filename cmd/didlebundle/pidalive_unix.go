//go:build unix

package main

import (
	"errors"
	"syscall"
)

// pidAlive reports whether a process with this pid exists. Signal 0 only checks; EPERM means it exists but is not ours.
// A reused pid is caught by the heartbeat age in classify.
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
