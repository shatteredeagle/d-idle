//go:build darwin

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// macOS: the menu bar item is the Swift helper release/macos/menubar (d.idle.app/Contents/MacOS/d.idle-menubar), a dumb renderer
// of `didle tray model --json`. The app's launcher writes its path to <support folder>/menubar-path on every start (the working
// copy lives outside the app, so it cannot find the app by itself); DIDLE_MENUBAR overrides it. The helper holds its own lock
// (a second copy ends at once), so starting it twice is harmless.

func runTrayUI(context.Context, *trayApp) error {
	return errors.New("the menu bar icon is the d.idle.app helper; start it with didle tray on")
}

// menubarHelper returns the helper's path, "" when none is known.
func menubarHelper(exe string, getenv func(string) string) string {
	if p := getenv("DIDLE_MENUBAR"); p != "" {
		return p
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(exe)), "menubar-path"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// realStartTray starts the helper for this working copy and lets it go. A failure is not an error of d.idle.
func realStartTray(exe, data string) {
	h := menubarHelper(exe, os.Getenv)
	if h == "" {
		return
	}
	if _, err := os.Stat(h); err != nil {
		return
	}
	args := []string{"--didle", exe}
	if data != filepath.Join(filepath.Dir(exe), "data") {
		args = append(args, "--data", data)
	}
	c := exec.Command(h, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err == nil {
		go func() { _ = c.Wait() }()
		_ = c.Process.Release()
	}
}
