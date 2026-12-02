//go:build linux

package main

import (
	"os/exec"
	"syscall"
)

// childAttrs makes the kernel send SIGTERM to the BOT when the launcher dies without cleaning up, so d2bot still gets
// to save the hero and quit d2d. The tap (hard) gets no Pdeathsig on purpose: the bot saves and quits d2d THROUGH the
// tap, and a tap that dies together with the launcher would make that fail (TASK-25 live). A tap left behind, and a
// d2d the bot did not manage to stop, are orphans that `didle stop`, `didle status` and the next start find and end
// (orphans.go). Pdeathsig fires when the launcher's THREAD exits; the launcher locks its main goroutine's thread for
// the run (main.go) so a scheduler move cannot trigger it early. V TestPdeathsigKill9 (a killed parent ends a child
// started this way).
func childAttrs(cmd *exec.Cmd, hard bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if !hard {
		cmd.SysProcAttr.Pdeathsig = syscall.SIGTERM
	}
}
