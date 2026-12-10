//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// afterStart: nothing to do after a start outside Windows (Linux sets Pdeathsig before it, see proc_linux.go).
func afterStart(*exec.Cmd) error { return nil }

// terminateProc asks the child to save and quit: SIGTERM, which d2bot turns into the save-and-quit.
func terminateProc(p *os.Process) error { return p.Signal(syscall.SIGTERM) }

// securePath: the 0600/0700 modes the files are created with are the whole protection here.
func securePath(string, bool) {}

// killTree ends the child and everything in its process group: the d2bot supervisor's worker and d2d would otherwise
// outlive a kill of the supervisor alone. The child leads its own group where childAttrs set one (Linux); elsewhere
// the group kill finds nothing and the child alone is killed.
func killTree(p *os.Process) error {
	if err := syscall.Kill(-p.Pid, syscall.SIGKILL); err == nil {
		return nil
	}
	return p.Kill()
}
