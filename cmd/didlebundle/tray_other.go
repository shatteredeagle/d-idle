//go:build !windows && !linux && !darwin

package main

import (
	"context"
	"errors"
)

// runTrayUI: no tray on this system (macOS has its own agent, which reads `didle tray model --json`).
func runTrayUI(context.Context, *trayApp) error {
	return errors.New("there is no tray icon on this system; use didle status, didle open and the notices")
}

// realStartTray: nothing to start.
func realStartTray(string, string) {}
