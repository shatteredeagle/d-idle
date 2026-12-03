//go:build linux

package d2denv

import (
	"os/exec"
	"syscall"
)

// ownGroup makes the kernel SIGTERM d2d (about 700 MB) when the bot that started it dies, so a bot killed with -9 or
// by the launcher's parent-death signal cannot leave the engine running (V TestSpawnPdeathsig). SIGTERM, not KILL:
// the bot saves and quits d2d itself before it exits on a normal stop, so this only catches the abnormal ones. The
// signal belongs to the forking thread: see startPinned.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
}
