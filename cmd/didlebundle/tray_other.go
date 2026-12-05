//go:build !windows && !darwin

package main

import (
	"context"
	"errors"
)

// runTrayUI: no tray here (see tray.go).
func runTrayUI(context.Context, *trayApp) error {
	return errors.New("there is no tray icon on this system; use didle status, didle open and the notices")
}

// realStartTray: nothing to start.
func realStartTray(string, string) {}
