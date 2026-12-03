//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

// realSpawn: CREATE_NO_WINDOW gives the copy a console without a window, which the clean stop needs (CTRL_BREAK to
// the children). U: the drill must confirm that GenerateConsoleCtrlEvent works from such a console; the plan's
// fallback is conhost.exe --headless (V in drill 2, docs/research/tray-monitoring-plan-2026-12-02.md section 3.1).
func realSpawn(exe string, args []string, logFile string) (int, error) {
	lf, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return 0, err
	}
	defer lf.Close()
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = lf, lf
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | createNewProcessGroup}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	_ = cmd.Process.Release()
	return pid, nil
}

// doubleClicked is true when this process is the only one on its console: Explorer made the console for a
// double-click; a shell (cmd, PowerShell, Windows Terminal) is a second process on it.
func doubleClicked() bool {
	proc := kernel32.NewProc("GetConsoleProcessList")
	var ids [4]uint32
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return n == 1
}
