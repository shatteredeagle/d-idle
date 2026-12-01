//go:build windows

package d2denv

import (
	"os/exec"
	"syscall"
)

// ownGroup starts d2d with no console. The launcher stops the bot with a console Break; a d2d that shares the console
// (or the bot's process group) gets it too and is gone before the bot's Save and Exit reaches it (V on Windows 11:
// d2d exited 0xc000013a, STATUS_CONTROL_C_EXIT, and the save failed). Its output goes to a file, so it needs no console.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000208} // CREATE_NEW_PROCESS_GROUP | DETACHED_PROCESS
}
