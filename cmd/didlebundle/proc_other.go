//go:build !linux && !windows

package main

import "os/exec"

// childAttrs: no orphan control on macOS yet (a watchdog is its own slice); Windows has proc_windows.go.
func childAttrs(*exec.Cmd, bool) {}
