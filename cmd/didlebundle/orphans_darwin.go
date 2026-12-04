//go:build darwin

package main

import (
	"os"
	"os/exec"
	"syscall"
	"time"
)

// realOrphanOps sweeps with ps (macOS has no /proc and the standard library has no sysctl process list). SIGTERM then
// SIGKILL as on Linux. U: nothing here ran on a Mac; the parsing is tested on text of the documented format.
func realOrphanOps(root string) *orphanOps {
	return &orphanOps{
		List: func(dataDir string) []procInfo {
			list, err := exec.Command("ps", psListArgs...).Output()
			if err != nil {
				return nil
			}
			env, err := exec.Command("ps", psEnvArgs...).Output()
			if err != nil {
				return nil
			}
			return bundleProcsFromPS(parsePsList(string(list), time.Local), parsePsEnv(string(env)), dataDir, root, os.Getpid())
		},
		Signal: func(pid int, sig syscall.Signal) error { return syscall.Kill(pid, sig) },
		After:  time.After,
	}
}
