//go:build !linux

package main

import "os/exec"

// childAttrs: no orphan control outside Linux yet (Job Object on Windows, a watchdog on macOS: later slices).
func childAttrs(*exec.Cmd) {}
