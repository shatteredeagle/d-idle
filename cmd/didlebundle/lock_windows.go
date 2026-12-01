//go:build windows

package main

import (
	"errors"
	"syscall"
)

const errSharingViolation = syscall.Errno(32) // ERROR_SHARING_VIOLATION

// AcquireLock takes the single-instance lock of one data root. Windows has no flock; the equivalent is to open the
// file with share mode 0 (nobody else may open it), which the kernel releases when the process dies, so a crash
// leaves no stale lock. U: not run on Windows; a sharing violation is the documented result of a second opener.
func AcquireLock(file string) (release func(), err error) {
	name, err := syscall.UTF16PtrFromString(file)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		if errors.Is(err, errSharingViolation) || errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			return nil, errors.New("another didle is already running on this data folder (stop it first, or use --data for a second one)")
		}
		return nil, err
	}
	return func() { syscall.CloseHandle(h) }, nil
}
