//go:build windows

package d2denv

import (
	"os/exec"
	"syscall"
)

// ownGroup starts d2d in its own process group. The launcher stops the bot with a console Break sent to the bot's group;
// a d2d in that group got it too and could be gone before the bot's Save and Exit reached it.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000200} // CREATE_NEW_PROCESS_GROUP
}
