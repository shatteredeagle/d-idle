package d2denv

import (
	"os/exec"
	"runtime"
	"sync"
)

// Pdeathsig is delivered when the OS thread that forked the child exits, and Go retires threads freely, so d2d is
// started from one dedicated locked thread that lives as long as the process (same pattern as launch.Spawner and
// d2bot's startFromLockedThread). Elsewhere it is a plain Start.
var (
	pinOnce sync.Once
	pinReqs = make(chan pinReq)
)

type pinReq struct {
	cmd  *exec.Cmd
	done chan error
}

func startPinned(cmd *exec.Cmd) error {
	pinOnce.Do(func() {
		go func() {
			runtime.LockOSThread() // never unlocked: the thread dies with the process
			for r := range pinReqs {
				r.done <- r.cmd.Start()
			}
		}()
	})
	done := make(chan error, 1)
	pinReqs <- pinReq{cmd, done}
	return <-done
}
