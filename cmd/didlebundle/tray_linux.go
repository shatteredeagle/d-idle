//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"d2lod-bot/internal/dbusmini"
	"d2lod-bot/internal/dbusmini/sni"
)

// The Linux tray (card linuxtray, docs/research/linux-tray-2026-12-05.md): a StatusNotifierItem on the session bus that
// draws the shared menu model (tray_model.go). It stays when d.idle stops, so Start works. It is silent and exits cleanly
// where there is nothing to show: no graphical session, no session bus, or another tray already running for this data
// folder. U: never run on a real desktop; the checks against a private bus are in tray_linux_test.go and the sni package.

// graphicalSession: a display server is reachable (X11 or Wayland).
func graphicalSession(getenv func(string) string) bool {
	return getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
}

func sniState(m TrayModel) sni.State {
	rows := make([]sni.MenuItem, 0, len(m.Items))
	for _, it := range m.Items {
		if it.Hidden {
			continue
		}
		rows = append(rows, sni.MenuItem{Key: it.ID, Label: it.Label, Enabled: it.Enabled, Separator: it.Type == "separator", Toggle: it.Type == "check", Checked: it.Checked})
	}
	return sni.State{Status: m.State.Status, Icon: m.State.Icon, Tip: m.State.Tooltip, Menu: rows}
}

func runTrayUI(ctx context.Context, app *trayApp) error {
	getenv := app.D.Getenv
	if getenv == nil || !graphicalSession(getenv) {
		return nil
	}
	addr := dbusmini.SessionAddress(getenv, app.D.UID)
	if addr == "" {
		return nil
	}
	if err := os.MkdirAll(app.Data, 0o700); err != nil {
		return nil
	}
	release, err := AcquireLock(filepath.Join(app.Data, "tray.lock"))
	if err != nil {
		return nil // another tray for this data folder
	}
	defer release()
	conn, err := dbusmini.Dial(ctx, addr, app.D.UID)
	if err != nil {
		return nil
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	app.OnExit = cancel // Quit d.idle: after the stop completed the tray ends
	model := app.Model()
	var item *sni.Item
	kick := make(chan struct{}, 1) // wakes the poll loop so it re-reads now and then every 500 ms until the state settles
	refresh := func() {
		model = app.Model()
		item.Update(sniState(model))
	}
	run := func(act *ModelAction) {
		if app.RunAction(ctx, act) {
			cancel()
			return
		}
		refresh() // the pending state ("Stopping...") shows at once
		select {
		case kick <- struct{}{}:
		default:
		}
	}
	item = sni.New(conn, sni.Config{
		ID: "didle", Title: "d.idle",
		Activate: func() {
			if m := app.Model(); m.Activate != nil {
				run(m.Activate)
			}
		},
		Click: func(key string) {
			m := app.Model()
			if it := m.item(key); it != nil && it.Enabled {
				run(it.Action)
			}
		},
		Show: refresh,
		Log:  func(f string, a ...any) { fmt.Fprintf(os.Stderr, "didle: tray: "+f+"\n", a...) },
	})
	if err := item.Start(ctx); err != nil {
		return nil // the bus refused the name or the connection: nothing to show, nothing to report
	}
	item.Update(sniState(model))
	tm := time.NewTimer(app.Interval())
	defer tm.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-conn.Done():
			return nil
		case <-kick:
			refresh()
		case <-tm.C:
			refresh()
		}
		if !tm.Stop() {
			select {
			case <-tm.C:
			default:
			}
		}
		tm.Reset(app.Interval())
	}
}

// realStartTray starts the hidden helper `didle tray run` for this data folder in its own session and lets it go. A
// failure is not an error of the launcher: the tray is a convenience.
func realStartTray(exe, data string) {
	logs := filepath.Join(data, "logs")
	_ = os.MkdirAll(logs, 0o700)
	lf, err := os.OpenFile(filepath.Join(logs, "tray.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer lf.Close()
	cmd := exec.Command(exe, "--data", data, "tray", "run")
	cmd.Stdout, cmd.Stderr = lf, lf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return
	}
	_ = cmd.Process.Release()
}
