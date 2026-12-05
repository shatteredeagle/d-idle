package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// The macOS menu bar item (card mactray; docs/research/mac-menubar-2026-12-05.md). All policy lives here, in Go, where it is
// unit tested: `didle tray model --json` prints what the menu looks like for the current status, `didle tray do ID` performs
// one entry. The Swift helper (release/macos/menubar) is a dumb renderer of that JSON and runs `didle tray do`; it never reads a
// status file or a token. The model is platform independent (tested on every OS); only the helper that draws it is macOS.

const (
	trayItemStart     = "start"
	trayItemAutostart = "autostart"
	trayModelSchema   = 1
)

// ModelItem is one row of the menu model. ID "" is a separator.
type ModelItem struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Enabled bool   `json:"enabled"`
	Checked bool   `json:"checked,omitempty"` // a toggle that is on (Start at login)
}

// Model is the JSON of `didle tray model --json` (schema 1). Never carries the dashboard token.
type Model struct {
	Schema  int         `json:"schema"`
	Enabled bool        `json:"enabled"` // false: the helper should end (didle tray off, DIDLE_NO_TRAY)
	Level   string      `json:"level"`
	Icon    string      `json:"icon"`  // idle, ok, attention, error (iconFor)
	Badge   bool        `json:"badge"` // a dot on the icon: attention or error
	Tip     string      `json:"tip"`
	Items   []ModelItem `json:"items"`
}

// uptimeText is "up 2h 5m", "up 7m", "up 40s".
func uptimeText(sec int64) string {
	d := time.Duration(sec) * time.Second
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("up %dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	case d >= time.Hour:
		return fmt.Sprintf("up %dh %dm", int(d.Hours()), int(d.Minutes())%60)
	case d >= time.Minute:
		return fmt.Sprintf("up %dm", int(d.Minutes()))
	}
	return fmt.Sprintf("up %ds", sec)
}

// statusLine is the disabled headline: what d.idle is doing, the hero's condition and the uptime. status --json carries no hero
// name or level (only the condition progress, stall, recovery, death), so none is shown.
func statusLine(s Status) string {
	var head string
	switch s.Level {
	case lvStopped:
		head = "Not running"
	case lvStarting:
		head = "Starting"
	case lvRunning:
		head = "Running"
	case lvGame:
		head = "Running (hero " + s.Hero + ")"
	case lvAttention:
		head = "Needs attention"
		if s.Attention > 0 {
			head = fmt.Sprintf("Needs attention (%d)", s.Attention)
		}
	case lvUpdateReady:
		head = "Running, an update is ready"
	case lvUnresponsive:
		head = "Needs attention: not answering"
	case lvStopping:
		head = "Stopping (saving the hero)"
	case lvCrashed:
		head = "Needs attention: stopped unexpectedly"
	default:
		head = clip(s.Summary, 60)
	}
	if s.Running && s.UptimeSec > 0 && s.Level != lvStopping {
		head += " - " + uptimeText(s.UptimeSec)
	}
	return head
}

// buildModel turns a status into the menu. The entries are those of the Windows tray (status line, dashboard, logs folder, stop,
// hide the icon) plus Start and the login toggle the owner asked for. Start and Stop are enabled only when they apply.
func buildModel(s Status, enabled, autostart bool) Model {
	up := s.Running
	icon := iconFor(s.Level)
	return Model{
		Schema: trayModelSchema, Enabled: enabled, Level: s.Level, Icon: icon,
		Badge: icon == iconAttention || icon == iconError,
		Tip:   trayTip(s),
		Items: []ModelItem{
			{trayItemStatus, statusLine(s), false, false},
			{"", "", false, false},
			{trayItemStart, "Start d.idle", !up && s.Level != lvStopping, false},
			{trayItemStop, "Stop d.idle (saves the hero first)", up && s.Level != lvStopping, false},
			{"", "", false, false},
			{trayItemOpen, "Open the dashboard", up, false},
			{trayItemLogs, "Open the logs folder", true, false},
			{"", "", false, false},
			{trayItemAutostart, "Start at login", true, autostart},
			{"", "", false, false},
			{trayItemHide, "Quit this menu bar icon (d.idle keeps running; use Stop to stop it)", true, false},
		},
	}
}

func autostartOn(d deps, dataDir string, custom bool) bool {
	st, err := autostartFor(d, dataDir, custom).status()
	return err == nil && st.On
}

func autostartFor(d deps, dataDir string, custom bool) autostartEnv {
	e := autostartEnv{GOOS: firstNonEmpty(d.GOOS, runtime.GOOS), Home: d.Home, Getenv: d.Getenv, Exe: d.Exe, Reg: d.Reg}
	if custom {
		e.Data = dataDir
	}
	if e.Reg == nil {
		e.Reg = regExe{Run: realReg}
	}
	return e
}

// cmdTrayModel is `didle tray model [--json]`: one status read, one model. Without --json it prints the labels, for people.
func cmdTrayModel(d deps, dataDir string, custom bool, args []string) int {
	set, err := LoadSettings(filepath.Join(dataDir, "didle.json"))
	if err != nil {
		fmt.Fprintf(d.Stderr, "didle: %v\n", err)
		return exitSetup
	}
	m := buildModel(d.status(dataDir), trayEnabled(set, d.Getenv), autostartOn(d, dataDir, custom))
	if len(args) == 1 && args[0] == "--json" {
		b, _ := json.Marshal(m)
		fmt.Fprintln(d.Stdout, string(b))
		return exitOK
	}
	for _, it := range m.Items {
		if it.ID == "" {
			continue
		}
		mark := " "
		if it.Checked {
			mark = "x"
		}
		on := "on "
		if !it.Enabled {
			on = "off"
		}
		fmt.Fprintf(d.Stdout, "[%s] %s %-10s %s\n", mark, on, it.ID, it.Label)
	}
	return exitOK
}

// cmdTrayDo is `didle tray do ID`: perform one menu entry and wait for it (the helper runs it as a child and does not block
// its menu). "hide" belongs to the helper and is refused here.
func cmdTrayDo(ctx context.Context, d deps, dataDir string, grace time.Duration, custom bool, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(d.Stderr, "didle: usage: didle tray do start|stop|open|logs|autostart")
		return exitSetup
	}
	switch args[0] {
	case trayItemOpen:
		return cmdOpen(d, dataDir)
	case trayItemLogs:
		if d.Open == nil {
			return exitFail
		}
		d.Open(filepath.Join(dataDir, "logs"))
		return exitOK
	case trayItemStop:
		return cmdStop(ctx, d, dataDir, grace)
	case trayItemStart:
		return trayStart(ctx, d, dataDir)
	case trayItemAutostart:
		e := autostartFor(d, dataDir, custom)
		want := "on"
		if st, err := e.status(); err == nil && st.On {
			want = "off"
		}
		return cmdAutostart(d, e, []string{want})
	}
	fmt.Fprintf(d.Stderr, "didle: tray do: unknown entry %q\n", args[0])
	return exitSetup
}

// trayStart is `didle --background`; when that says there is no game folder and hero yet it opens the first-run page instead
// (what a double-click on the app does), as a detached process with its output in logs/app.log.
func trayStart(ctx context.Context, d deps, dataDir string) int {
	if d.status(dataDir).Running {
		fmt.Fprintln(d.Stdout, "didle: already running")
		return exitOK
	}
	q, _, _ := quietDeps(d)
	rc := run(ctx, []string{"--data", dataDir, "--background"}, q)
	if rc != exitSetup {
		return rc
	}
	spawn := d.Spawn
	if spawn == nil {
		spawn = realSpawn
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "logs"), 0o700); err != nil {
		return exitFail
	}
	if _, err := spawn(d.Exe, []string{"--data", dataDir, "--setup", "--open"}, filepath.Join(dataDir, "logs", "app.log")); err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot open the first-run page: %v\n", err)
		return exitFail
	}
	return exitOK
}
