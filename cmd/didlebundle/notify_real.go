package main

import (
	"os"
	"os/exec"
	"runtime"
	"time"
)

// realNotifyStart starts the command with its window hidden and reaps it in the background; a command that hangs is
// killed after a minute.
func realNotifyStart(name string, args, env []string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		t := time.AfterFunc(time.Minute, func() { _ = cmd.Process.Kill() })
		_ = cmd.Wait()
		t.Stop()
	}()
	return nil
}

func lookPath(name string) (string, error) { return exec.LookPath(name) }

func goosNow() string { return runtime.GOOS }
