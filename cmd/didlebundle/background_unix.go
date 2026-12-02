//go:build unix

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// realSpawn runs the copy in a new session, so closing the terminal does not end it; its output goes to the log.
func realSpawn(exe string, args []string, logFile string) (int, error) {
	lf, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return 0, err
	}
	defer lf.Close()
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = lf, lf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	go func() { _ = cmd.Wait() }() // reaped while this process still lives (it exits soon after)
	return cmd.Process.Pid, nil
}

func doubleClicked() bool { return false }
