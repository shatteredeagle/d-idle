//go:build linux

package main

import (
	"os/exec"
	"syscall"
)

// childAttrs makes the kernel send SIGTERM to the child when the launcher dies without cleaning up (the orphan
// control the research doc names as missing without a container). SIGTERM, not SIGKILL, so d2bot still gets to save
// the hero. Pdeathsig fires when the launcher's THREAD exits; the launcher locks its main goroutine's thread for the
// run (main.go) so a scheduler move cannot trigger it early. U: not drilled with a real kill of the launcher.
func childAttrs(cmd *exec.Cmd, _ bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM, Setpgid: true}
}
