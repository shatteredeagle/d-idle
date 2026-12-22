//go:build windows

package main

import "os"

// pgidOf: Windows has no process groups; -1 is the same "unknown" the Unix
// version returns on error.
func pgidOf(pid int) int { return -1 }

func killPID(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}
