//go:build !linux && !windows

package main

import (
	"os/exec"
	"syscall"
)

// childAttrs: macOS has no Pdeathsig. Each child leads its own process group (so killTree ends the supervisor, its
// worker and d2d together, and a terminal Ctrl+C does not hit the tap before the bot has saved). The orphan cases are
// covered by the parent watch the plan switches on (parentenv_darwin.go) and the next-start sweep (orphans_darwin.go).
// Windows has proc_windows.go.
func childAttrs(cmd *exec.Cmd, hard bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
