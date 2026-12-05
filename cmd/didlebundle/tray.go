package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The tray icon (card notiftray; user decision 2026-12-03; docs/research/tray-monitoring-plan-2026-12-02.md). Standard library
// only, so there is one implementation: Windows (tray_windows.go: Shell_NotifyIconW through syscall). Linux has no tray: its
// StatusNotifierItem protocol needs D-Bus, which the standard library does not speak; the desktop notices (notify.go), `didle
// status` and the browser dashboard are the controls there. The tray is a separate hidden process of the same exe
// (`didle tray run`) so a fault in it never reaches the bot; it only reads the status files and writes the stop request, like
// `didle status` and `didle stop`, and it ends by itself when the launcher is gone. Opt out: `didle tray off` (didle.json
// "tray": false) or the environment variable DIDLE_NO_TRAY=1.

const (
	trayPoll       = 2 * time.Second
	trayGiveUp     = 30 * time.Second // a tray that never sees a running launcher ends after this
	trayGoneAfter  = 2                // stopped polls in a row, after a launcher was seen, before the tray ends
	trayTipMax     = 127
	trayStopPoll   = 400 * time.Millisecond
	trayItemOpen   = "open"
	trayItemLogs   = "logs"
	trayItemStop   = "stop"
	trayItemHide   = "hide"
	trayItemStatus = "status"
)

// Icon kinds: the platform maps each to an icon (Windows: a stock icon, no resource file in the bundle).
const (
	iconIdle      = "idle"      // not running, starting, stopping
	iconOK        = "ok"        // running
	iconAttention = "attention" // a question for the player, or the hero died
	iconError     = "error"     // crashed, unresponsive
)

// trayItem is one menu row; ID "" is a separator.
type trayItem struct {
	ID      string
	Label   string
	Enabled bool
}

// iconFor maps a status level (status.go) to an icon kind. The table is the one of the plan, section 4.
func iconFor(level string) string {
	switch level {
	case lvRunning, lvGame, lvUpdateReady:
		return iconOK
	case lvAttention, lvUnresponsive:
		return iconAttention
	case lvCrashed:
		return iconError
	}
	return iconIdle
}

// trayTip is the tooltip: one line, never the token.
func trayTip(s Status) string {
	t := "d.idle: " + s.Summary
	if s.Level == lvAttention && s.Attention > 0 {
		t = fmt.Sprintf("d.idle: needs you (%d)", s.Attention)
	}
	return clip(t, trayTipMax)
}

// trayItems is the menu for a status: the headline (disabled), then the actions that make sense for it.
func trayItems(s Status) []trayItem {
	up := s.Running
	return []trayItem{
		{trayItemStatus, clip(s.Summary, 60), false},
		{"", "", false},
		{trayItemOpen, "Open the dashboard", up},
		{trayItemLogs, "Open the logs folder", true},
		{"", "", false},
		{trayItemStop, "Stop d.idle (saves the hero first)", up && s.Level != lvStopping},
		{trayItemHide, "Hide this icon (d.idle keeps running)", true},
	}
}

// trayApp is the platform-independent half: it polls the status and performs the menu actions. The platform half draws.
type trayApp struct {
	D       deps
	Data    string
	Grace   time.Duration
	started time.Time
	seenPID int
	gone    int
	last    Status
}

// Tick reads the status once. It returns false when the tray should end: the launcher it watched is gone (or never came),
// or another launcher took over (it has its own tray).
func (a *trayApp) Tick() (Status, bool) {
	s := a.D.status(a.Data)
	a.last = s
	if a.started.IsZero() {
		a.started = a.D.clock()
	}
	switch {
	case s.Running && a.seenPID == 0:
		a.seenPID = s.PID
	case s.Running && s.PID != a.seenPID:
		return s, false
	}
	if s.Level == lvStopped || s.Level == lvCrashed {
		if a.seenPID == 0 {
			return s, a.D.clock().Sub(a.started) < trayGiveUp
		}
		a.gone++
		return s, a.gone < trayGoneAfter
	}
	a.gone = 0
	return s, true
}

// Do runs a menu item. hide reports that the tray itself should end. Stop runs in the background so the menu stays alive.
func (a *trayApp) Do(ctx context.Context, id string) (hide bool) {
	switch id {
	case trayItemOpen:
		d, _, _ := quietDeps(a.D)
		cmdOpen(d, a.Data)
	case trayItemLogs:
		if a.D.Open != nil {
			a.D.Open(filepath.Join(a.Data, "logs"))
		}
	case trayItemStop:
		d, _, _ := quietDeps(a.D)
		go cmdStop(ctx, d, a.Data, a.Grace)
	case trayItemHide:
		return true
	}
	return false
}

// quietDeps is d with its output thrown away: a hidden process has no console to print to.
func quietDeps(d deps) (deps, *discard, *discard) {
	o, e := &discard{}, &discard{}
	d.Stdout, d.Stderr = o, e
	return d, o, e
}

type discard struct{}

func (*discard) Write(p []byte) (int, error) { return len(p), nil }

// trayEnabled: on unless the setting or DIDLE_NO_TRAY says otherwise.
func trayEnabled(set Settings, getenv func(string) string) bool {
	if getenv != nil && getenv("DIDLE_NO_TRAY") != "" && getenv("DIDLE_NO_TRAY") != "0" {
		return false
	}
	return set.Tray == nil || *set.Tray
}

// cmdTray is `didle tray [on|off|status|run]`.
func cmdTray(ctx context.Context, d deps, dataDir string, grace time.Duration, custom bool, args []string) int {
	file := filepath.Join(dataDir, "didle.json")
	if len(args) == 0 || args[0] == "status" {
		set, err := LoadSettings(file)
		if err != nil {
			fmt.Fprintf(d.Stderr, "didle: %v\n", err)
			return exitSetup
		}
		state := "on"
		if !trayEnabled(set, d.Getenv) {
			state = "off"
		}
		fmt.Fprintf(d.Stdout, "didle: tray icon %s (%s)\n", state, trayWhere(firstNonEmpty(d.GOOS)))
		return exitOK
	}
	switch args[0] {
	case "model":
		return cmdTrayModel(d, dataDir, custom, args[1:])
	case "do":
		return cmdTrayDo(ctx, d, dataDir, grace, custom, args[1:])
	case "on", "off":
		set, err := LoadSettings(file)
		if err != nil {
			fmt.Fprintf(d.Stderr, "didle: %v\n", err)
			return exitSetup
		}
		v := args[0] == "on"
		set.Tray = &v
		if err := os.MkdirAll(dataDir, 0o700); err != nil {
			fmt.Fprintf(d.Stderr, "didle: %v\n", err)
			return exitFail
		}
		if err := SaveSettings(file, set); err != nil {
			fmt.Fprintf(d.Stderr, "didle: cannot save the settings: %v\n", err)
			return exitFail
		}
		if firstNonEmpty(d.GOOS) == "darwin" {
			if v && d.StartTray != nil { // the menu bar helper has its own lock: a second copy ends at once
				d.StartTray(d.Exe, dataDir)
			}
			fmt.Fprintln(d.Stdout, "didle: saved; the menu bar icon follows ("+map[bool]string{true: "starting it now", false: "it ends within a few seconds"}[v]+")")
			return exitOK
		}
		fmt.Fprintln(d.Stdout, "didle: saved; the icon follows at the next start of d.idle")
		return exitOK
	case "run": // internal: the hidden helper the launcher starts
		app := &trayApp{D: d, Data: dataDir, Grace: grace}
		if err := runTrayUI(ctx, app); err != nil {
			fmt.Fprintf(d.Stderr, "didle: tray: %v\n", err)
			return exitFail
		}
		return exitOK
	}
	fmt.Fprintln(d.Stderr, "didle: usage: didle tray [status] | on | off | model [--json] | do ID")
	return exitSetup
}

func trayWhere(goos string) string {
	if goos == "windows" {
		return "Windows notification area; Windows may keep it under the ^ overflow arrow until you drag it out"
	}
	if goos == "darwin" {
		return "macOS menu bar; shown by the app d.idle.app, also while d.idle is stopped"
	}
	return "no tray on this system: use didle status, didle open and the notices"
}
