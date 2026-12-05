//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// scheduleSelfDelete starts a detached cmd that waits a few seconds (this process must have exited) and deletes the
// helper copy. No admin rights, no reboot entry. The caller checked isHelperCopy, so path holds no quote.
func scheduleSelfDelete(path string) {
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
		CmdLine:       `cmd.exe /d /c "ping -n 4 127.0.0.1 >nul & del /f /q "` + path + `""`,
	}
	_ = cmd.Start()
}
