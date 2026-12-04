//go:build darwin

package d2denv

import (
	"os/exec"
	"syscall"
)

// ownGroup puts d2d in its own process group. macOS has no Pdeathsig, so there is no kernel cleanup when the bot is
// killed with -9 (the bot's parent watch and the launcher's next-start sweep are the backstops, docs/standalone-macos.md);
// the group keeps a terminal Ctrl+C from reaching d2d before the bot has saved and quit it, as on Windows. U: not run on a Mac.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
