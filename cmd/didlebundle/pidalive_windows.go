//go:build windows

package main

import (
	"errors"
	"syscall"
)

const (
	processQueryLimited = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
	stillActive         = 259    // STILL_ACTIVE
)

// pidAlive reports whether a process with this pid is still running. U: not run on Windows (cross-vetted only).
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(processQueryLimited, false, uint32(pid))
	if err != nil {
		return errors.Is(err, syscall.ERROR_ACCESS_DENIED) // exists, not ours to open
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return true
	}
	return code == stillActive
}
