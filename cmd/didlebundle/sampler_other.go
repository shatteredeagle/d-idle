//go:build !windows

package main

import "os"

// platformSampler reads /proc where there is one (Linux); nil elsewhere (macOS has no sampler yet).
func platformSampler(rootPid int) func() (uint64, int, bool) {
	if _, err := os.Stat("/proc/self/stat"); err != nil {
		return nil
	}
	return EngineSampler(os.DirFS("/proc"), rootPid, "d2d", os.Getpagesize())
}
