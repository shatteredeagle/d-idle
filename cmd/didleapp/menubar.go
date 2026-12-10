package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// The menu bar helper (release/macos/menubar, built into Contents/MacOS/d.idle-menubar). It is a dumb renderer of
// `didle tray model --json`; design: docs/research/mac-menubar-2026-12-05.md. This launcher
//   - records the helper's path in <support>/menubar-path on every start, because the working copy's didle (which also starts the
//     helper when it runs, e.g. at login) lives outside the app and cannot find it;
//   - starts the helper on a double-click, so the icon is there while d.idle is stopped. The helper holds its own lock, so a
//     second start ends at once, and it ends by itself when the tray setting or DIDLE_NO_TRAY says no.

const menubarName = "d.idle-menubar"

// menubarHelper returns the helper next to the launcher, "" when this build has none.
func menubarHelper(exeDir string) string {
	p := filepath.Join(exeDir, menubarName)
	if fi, err := os.Stat(p); err != nil || fi.IsDir() {
		return ""
	}
	return p
}

// recordMenubar writes the helper path where the working copy's didle looks for it (only when it changed).
func recordMenubar(sup, helper string) error {
	f := filepath.Join(sup, "menubar-path")
	if b, err := os.ReadFile(f); err == nil && string(b) == helper+"\n" {
		return nil
	}
	if err := os.MkdirAll(sup, 0o755); err != nil {
		return err
	}
	tmp := f + ".tmp"
	if err := os.WriteFile(tmp, []byte(helper+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}

// startMenubar starts the helper detached (own session, no output kept).
func startMenubar(helper, didle string) {
	c := exec.Command(helper, "--didle", didle)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err == nil {
		go func() { _ = c.Wait() }()
		_ = c.Process.Release()
	}
}
