package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"d2lod-bot/internal/dbusmini"
)

// The tray icon (cards notiftray and linuxtray; user decisions 2026-12-03 and 2026-12-05;
// docs/research/tray-monitoring-plan-2026-12-02.md, docs/research/linux-tray-2026-12-05.md). Standard library only, one
// implementation per platform: Windows (tray_windows.go: Shell_NotifyIconW through syscall) and Linux (tray_linux.go: a
// StatusNotifierItem over the small D-Bus client in internal/dbusmini). macOS has its own agent. All of them draw one menu
// model (tray_model.go, docs/tray-model.md). The tray is a separate hidden process of the same exe (`didle tray run`) so a
// fault in it never reaches the bot; it only reads the status files and runs didle's own commands. It stays when d.idle stops, so the menu can
// Start it again; it ends on Hide/Quit, on `didle tray off` and when the user logs off. Opt out: `didle tray off`
// (didle.json "tray": false) or the environment variable DIDLE_NO_TRAY=1.

const (
	trayPoll      = 2 * time.Second
	trayGiveUp    = 30 * time.Second // a tray that never sees a running launcher ends after this
	trayGoneAfter = 2                // stopped polls in a row, after a launcher was seen, before the tray ends
	trayTipMax    = 127
	trayStopPoll  = 400 * time.Millisecond
)

// Icon kinds: the platform maps each to an icon (Windows: a stock icon, no resource file in the bundle).
const (
	iconIdle      = "idle"      // not running (dimmed or outlined)
	iconBusy      = "busy"      // starting or stopping (dimmed with a small dot)
	iconOK        = "ok"        // running
	iconAttention = "attention" // a question for the player, or the hero died
	iconError     = "error"     // crashed, unresponsive
)

// iconFor maps a status level (status.go) to an icon kind. The table is the one of the plan, section 4.
func iconFor(level string) string {
	switch level {
	case lvRunning, lvGame, lvUpdateReady:
		return iconOK
	case lvAttention, lvUnresponsive:
		return iconAttention
	case lvCrashed:
		return iconError
	case lvStarting, lvStopping:
		return iconBusy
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

// trayApp is the platform-independent half: it polls the status and performs the menu actions. The platform half draws.
type trayApp struct {
	D       deps
	Data    string
	Grace   time.Duration
	Persist bool // stay when the launcher is gone, so the menu can Start it again (all platforms); the old exit rules stay for tests
	started time.Time
	seenPID int
	gone    int
	lastMu  sync.Mutex // guards last: the menu goroutine (Model) and the poll loop (Tick, Interval) both touch it
	last    Status
	tr      transition
	stopRun sync.WaitGroup // the stop run Quit started; stopAndExit does not wait for it past QuitWait, tests join it

	OnExit   func()                               // the front end ends the tray (Quit d.idle after a completed stop)
	QuitWait time.Duration                        // how long Quit waits for the stop; 0: trayQuitWait
	After    func(time.Duration) <-chan time.Time // nil: time.After; tests inject
}

// Tick reads the status once. It returns false when the tray should end: the launcher it watched is gone (or never came),
// or another launcher took over (it has its own tray).
func (a *trayApp) Tick() (Status, bool) {
	s := a.D.status(a.Data)
	a.setLast(s)
	if a.Persist {
		// stays when the launcher is gone, but `didle tray off` or DIDLE_NO_TRAY ends it
		set, _ := LoadSettings(filepath.Join(a.Data, "didle.json"))
		return s, trayEnabled(set, a.D.Getenv)
	}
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
func cmdTray(ctx context.Context, d deps, dataDir string, grace time.Duration, args []string) int {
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
		if firstNonEmpty(d.GOOS, runtime.GOOS) == "darwin" {
			if v && d.StartTray != nil { // the menu bar helper has its own lock: a second copy ends at once
				d.StartTray(d.Exe, dataDir)
			}
			fmt.Fprintln(d.Stdout, "didle: saved; the menu bar icon follows within a few seconds")
			return exitOK
		}
		fmt.Fprintln(d.Stdout, "didle: saved; the icon follows at the next start of d.idle")
		return exitOK
	case "model":
		return cmdTrayModel(d, dataDir, args[1:])
	case "run": // internal: the hidden helper the launcher starts
		app := &trayApp{D: d, Data: dataDir, Grace: grace, Persist: true}
		if err := runTrayUI(ctx, app); err != nil {
			fmt.Fprintf(d.Stderr, "didle: tray: %v\n", err)
			return exitFail
		}
		return exitOK
	}
	fmt.Fprintln(d.Stderr, "didle: usage: didle tray [status] | on | off | model [--json]")
	return exitSetup
}

func trayWhere(goos string) string {
	if goos == "windows" {
		return "Windows notification area; Windows may keep it under the ^ overflow arrow until you drag it out"
	}
	if goos == "linux" {
		return "desktop notification area through StatusNotifierItem: KDE shows it; GNOME needs the AppIndicator extension; none on a machine without a graphical session"
	}
	if goos == "darwin" {
		return "macOS menu bar, drawn by the helper inside d.idle.app; it stays while d.idle is stopped"
	}
	return "no tray on this system: use didle status, didle open and the notices"
}

// trayWanted: does the launcher start the tray helper here? Windows always; Linux only with a graphical session and a
// session bus (a server or a container gets nothing and prints nothing).
func trayWanted(d deps, goos string) bool {
	switch goos {
	case "windows":
		return true
	case "darwin":
		return true // the app's menu bar helper; realStartTray does nothing when no helper is known (a bare bundle)
	case "linux":
		return d.Getenv != nil && (d.Getenv("DISPLAY") != "" || d.Getenv("WAYLAND_DISPLAY") != "") && dbusmini.SessionAddress(d.Getenv, d.UID) != ""
	}
	return false
}
