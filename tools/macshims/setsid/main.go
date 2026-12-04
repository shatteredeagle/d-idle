// Command setsid is a minimal macOS stand-in for util-linux setsid(1): `setsid CMD...` makes this process the
// leader of a new session (pid == pgid == sid, which tools/agentrun.sh records and kills by) and execs CMD in place,
// so the pid does not change. When the caller already leads its group (setsid(2) fails with EPERM) it falls back to
// a child in a new session, like util-linux does. Card macfleet.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: setsid CMD...")
		os.Exit(64)
	}
	path, err := exec.LookPath(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "setsid:", err)
		os.Exit(127)
	}
	if _, err := syscall.Setsid(); err == nil {
		fmt.Fprintln(os.Stderr, "setsid:", syscall.Exec(path, os.Args[1:], os.Environ()))
		os.Exit(126)
	}
	c := exec.Command(path, os.Args[2:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "setsid:", err)
		os.Exit(127)
	}
}
