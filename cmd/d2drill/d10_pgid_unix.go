//go:build !windows

package main

import "syscall"

func pgidOf(pid int) int {
	g, err := syscall.Getpgid(pid)
	if err != nil {
		return -1
	}
	return g
}

func killPID(pid int) error { return syscall.Kill(pid, syscall.SIGKILL) }
