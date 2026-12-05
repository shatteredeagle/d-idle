package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The tray menu model (card linuxtray; schema in docs/tray-model.md). The policy of the menu, what it says, which rows
// are on and what a click does, lives here and nowhere else: the Windows tray (tray_windows.go), the Linux tray
// (tray_linux.go) and a macOS agent (`didle tray model --json`) only draw it and run the actions it names.

const modelSchema = 1

// ModelAction is what a click does. Exactly one field is set.
//
//	Argv: run `didle --data <data> <argv...>` (the tray runs it in process, an outside tray as a command).
//	OpenPath: open this folder (relative to the data folder) in the file manager.
//	Local: an act of the tray itself ("quit": end the tray process, d.idle keeps running).
type ModelAction struct {
	Argv     []string `json:"argv,omitempty"`
	OpenPath string   `json:"open_path,omitempty"`
	Local    string   `json:"local,omitempty"`
}

// ModelItem is one row. Type is "", "separator" or "check". A hidden row is not drawn on this platform.
type ModelItem struct {
	ID      string       `json:"id"`
	Label   string       `json:"label,omitempty"`
	Type    string       `json:"type,omitempty"`
	Enabled bool         `json:"enabled"`
	Hidden  bool         `json:"hidden,omitempty"`
	Checked bool         `json:"checked,omitempty"`
	Action  *ModelAction `json:"action,omitempty"`
}

// ModelState is the icon's side: what the status looks like.
type ModelState struct {
	Level   string `json:"level"`
	Icon    string `json:"icon"`   // iconIdle, iconOK, iconAttention, iconError
	Status  string `json:"status"` // StatusNotifierItem words: Active, Passive, NeedsAttention
	Tooltip string `json:"tooltip"`
}

// TrayModel is the whole answer of `didle tray model --json`.
type TrayModel struct {
	Schema     int          `json:"schema"`
	GOOS       string       `json:"goos"`
	Persistent bool         `json:"persistent"` // the tray stays when d.idle stops, so Start can be used (false on Windows)
	State      ModelState   `json:"state"`
	Items      []ModelItem  `json:"items"`
	Activate   *ModelAction `json:"activate,omitempty"` // a left click
}

// Row ids, stable for outside trays.
const (
	mStatus    = "status"
	mStart     = "start"
	mStop      = "stop"
	mOpen      = "open"
	mLogs      = "logs"
	mAutostart = "autostart"
	mQuit      = "quit"
)

// autostartInfo is what the model needs of `didle autostart`.
type autostartInfo struct {
	Known bool // false: autostart cannot be read here (the row is hidden)
	On    bool // an entry exists and will run
}

func humanUptime(sec int64) string {
	d := time.Duration(sec) * time.Second
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	case d >= time.Hour:
		return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return "under a minute"
}

// statusLine is the first row: Running / Not running / Needs attention, the hero's state and the uptime when known.
// `didle status --json` has no hero name or level (Hero is a state word), so none is shown.
func statusLine(s Status) string {
	var t string
	switch s.Level {
	case lvRunning:
		t = "Running"
	case lvGame:
		t = "Running, hero " + s.Hero
	case lvUpdateReady:
		t = "Running, update ready"
	case lvAttention:
		switch {
		case s.Attention > 0:
			t = fmt.Sprintf("Needs attention (%d)", s.Attention)
		case s.Hero == "death":
			t = "Needs attention: the hero died"
		default:
			t = "Needs attention"
		}
	case lvUnresponsive:
		t = "Needs attention: not answering"
	case lvStarting:
		t = "Starting"
	case lvStopping:
		t = "Stopping"
	case lvCrashed:
		t = "Not running (crashed)"
	default:
		t = "Not running"
	}
	if s.Running && s.UptimeSec > 0 {
		t += ", up " + humanUptime(s.UptimeSec)
	}
	return clip(t, 60)
}

func sniStatus(level string) string {
	switch level {
	case lvRunning, lvGame, lvUpdateReady, lvStarting, lvStopping:
		return "Active"
	case lvAttention, lvUnresponsive, lvCrashed:
		return "NeedsAttention"
	}
	return "Passive"
}

// buildModel is the one place that decides the menu. persistent: the tray outlives the launcher (not on Windows,
// whose tray ends two polls after the launcher is gone).
func buildModel(s Status, goos string, as autostartInfo) TrayModel {
	up := s.Running
	idle := !up && s.Level != lvStarting && s.Level != lvStopping
	hide := "Quit tray icon (d.idle keeps running)"
	if goos == "windows" {
		hide = "Hide this icon (d.idle keeps running)"
	}
	toggle := []string{"autostart", "on"}
	if as.On {
		toggle = []string{"autostart", "off"}
	}
	items := []ModelItem{
		{ID: mStatus, Label: statusLine(s)},
		{ID: "sep1", Type: "separator"},
		{ID: mStart, Label: "Start d.idle", Enabled: idle, Action: &ModelAction{Argv: []string{"--background"}}},
		{ID: mStop, Label: "Stop d.idle (saves the hero first)", Enabled: up && s.Level != lvStopping, Action: &ModelAction{Argv: []string{"stop"}}},
		{ID: mOpen, Label: "Open the dashboard", Enabled: up, Action: &ModelAction{Argv: []string{"open"}}},
		{ID: mLogs, Label: "Open the logs folder", Enabled: true, Action: &ModelAction{OpenPath: "logs"}},
		{ID: "sep2", Type: "separator"},
		{ID: mAutostart, Label: "Start at login", Type: "check", Enabled: as.Known, Hidden: !as.Known, Checked: as.On, Action: &ModelAction{Argv: toggle}},
		{ID: mQuit, Label: hide, Enabled: true, Action: &ModelAction{Local: "quit"}},
	}
	m := TrayModel{Schema: modelSchema, GOOS: goos, Persistent: goos != "windows",
		State: ModelState{Level: s.Level, Icon: iconFor(s.Level), Status: sniStatus(s.Level), Tooltip: trayTip(s)}, Items: items}
	if up {
		m.Activate = &ModelAction{Argv: []string{"open"}}
	}
	return m
}

// autostartFor reads `didle autostart status` for the data folder the tray watches.
func (d deps) autostartEnvFor(dataDir string) autostartEnv {
	e := autostartEnv{GOOS: firstNonEmpty(d.GOOS, runtime.GOOS), Home: d.Home, Getenv: d.Getenv, Exe: d.Exe, Reg: d.Reg}
	if dataDir != filepath.Join(filepath.Dir(d.Exe), "data") {
		e.Data = dataDir
	}
	if e.Reg == nil {
		e.Reg = regExe{Run: realReg}
	}
	return e
}

func (d deps) autostartInfo(dataDir string) autostartInfo {
	st, err := d.autostartEnvFor(dataDir).status()
	if err != nil {
		return autostartInfo{}
	}
	return autostartInfo{Known: true, On: st.On && !st.Disabled}
}

func (d deps) trayModel(dataDir string) TrayModel {
	return buildModel(d.status(dataDir), firstNonEmpty(d.GOOS, runtime.GOOS), d.autostartInfo(dataDir))
}

// cmdTrayModel is `didle tray model [--json]`.
func cmdTrayModel(d deps, dataDir string, args []string) int {
	asJSON := false
	for _, a := range args {
		if a != "--json" && a != "-json" {
			fmt.Fprintln(d.Stderr, "didle: usage: didle tray model [--json]")
			return exitSetup
		}
		asJSON = true
	}
	m := d.trayModel(dataDir)
	if asJSON {
		b, _ := json.MarshalIndent(m, "", "  ")
		fmt.Fprintf(d.Stdout, "%s\n", b)
		return exitOK
	}
	fmt.Fprintf(d.Stdout, "icon %s, %s, tip: %s\n", m.State.Icon, m.State.Status, m.State.Tooltip)
	for _, it := range m.Items {
		switch {
		case it.Hidden:
		case it.Type == "separator":
			fmt.Fprintln(d.Stdout, "  ----")
		default:
			box := ""
			if it.Type == "check" {
				box = "[ ] "
				if it.Checked {
					box = "[x] "
				}
			}
			off := ""
			if !it.Enabled {
				off = " (off)"
			}
			fmt.Fprintf(d.Stdout, "  %s%s%s\n", box, it.Label, off)
		}
	}
	return exitOK
}

// RunAction performs a model action for the tray process. quit reports that the tray should end. A long action (stop,
// start) runs in the background so the menu stays alive.
func (a *trayApp) RunAction(ctx context.Context, act *ModelAction) (quit bool) {
	switch {
	case act == nil:
	case act.Local == "quit":
		return true
	case act.OpenPath != "":
		if a.D.Open != nil && !strings.Contains(act.OpenPath, "..") {
			a.D.Open(filepath.Join(a.Data, act.OpenPath))
		}
	case len(act.Argv) > 0:
		d, _, _ := quietDeps(a.D)
		args := append([]string{"--data", a.Data}, act.Argv...)
		if a.Grace > 0 {
			args = append([]string{"--grace", a.Grace.String()}, args...)
		}
		go run(ctx, args, d)
	}
	return false
}

// ModelItemByID finds a row; used by the platform halves to map a click to its action.
func (m TrayModel) item(id string) *ModelItem {
	for i := range m.Items {
		if m.Items[i].ID == id {
			return &m.Items[i]
		}
	}
	return nil
}
