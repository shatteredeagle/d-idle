package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ids(m TrayModel, hidden bool) []string {
	var out []string
	for _, it := range m.Items {
		if it.Hidden == hidden {
			out = append(out, it.ID)
		}
	}
	return out
}

func rowOf(t *testing.T, m TrayModel, id string) ModelItem {
	t.Helper()
	it := m.item(id)
	if it == nil {
		t.Fatalf("no row %s", id)
	}
	return *it
}

func TestModelEntriesPerGOOS(t *testing.T) {
	up := Status{Level: lvRunning, Running: true, Summary: "running"}
	want := "sep1,status,start,stop,open,logs,sep2,autostart,quit"
	for _, goos := range []string{"windows", "linux", "darwin"} {
		m := buildModel(up, goos, autostartInfo{Known: true})
		got := strings.Split(want, ",")
		if g := ids(m, false); strings.Join(sortStrings(g), ",") != strings.Join(sortStrings(got), ",") {
			t.Errorf("%s rows %v", goos, g)
		}
		if m.Schema != modelSchema || m.GOOS != goos || !m.Persistent {
			t.Errorf("%s header %+v", goos, m)
		}
		quit := rowOf(t, m, mQuit)
		if goos == "windows" && quit.Label != "Hide this icon (d.idle keeps running)" {
			t.Errorf("windows keeps its label: %q", quit.Label)
		}
		if goos != "windows" && quit.Label != "Quit tray icon (d.idle keeps running)" {
			t.Errorf("%s: %q", goos, quit.Label)
		}
		if quit.Action.Local != "quit" || !quit.Enabled {
			t.Errorf("%s quit: %+v", goos, quit)
		}
	}
	// where autostart cannot be read the row is hidden, not faked
	m := buildModel(up, "freebsd", autostartInfo{})
	if r := rowOf(t, m, mAutostart); !r.Hidden || r.Enabled {
		t.Errorf("unknown autostart: %+v", r)
	}
}

func sortStrings(s []string) []string {
	out := append([]string(nil), s...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func TestModelEnabledFlagsPerStatus(t *testing.T) {
	type on struct{ start, stop, open bool }
	for _, c := range []struct {
		name string
		s    Status
		want on
	}{
		{"running", Status{Level: lvRunning, Running: true}, on{false, true, true}},
		{"game", Status{Level: lvGame, Running: true, Hero: "stall"}, on{false, true, true}},
		{"attention", Status{Level: lvAttention, Running: true, Attention: 1}, on{false, true, true}},
		{"unresponsive", Status{Level: lvUnresponsive, Running: true}, on{false, true, true}},
		{"stopped", Status{Level: lvStopped}, on{true, false, false}},
		{"crashed", Status{Level: lvCrashed}, on{true, false, false}},
		{"starting", Status{Level: lvStarting}, on{false, false, false}},
		{"stopping", Status{Level: lvStopping, Running: true}, on{false, false, true}},
	} {
		m := buildModel(c.s, "linux", autostartInfo{Known: true})
		got := on{rowOf(t, m, mStart).Enabled, rowOf(t, m, mStop).Enabled, rowOf(t, m, mOpen).Enabled}
		if got != c.want {
			t.Errorf("%s: %+v want %+v", c.name, got, c.want)
		}
		if rowOf(t, m, mStatus).Enabled || !rowOf(t, m, mLogs).Enabled {
			t.Errorf("%s: the headline is never a button and the logs always open", c.name)
		}
		if (m.Activate != nil) != c.s.Running {
			t.Errorf("%s: left click %v", c.name, m.Activate)
		}
	}
}

func TestModelStatusLineAndState(t *testing.T) {
	for _, c := range []struct {
		s          Status
		line, want string
		stat, icon string
	}{
		{Status{Level: lvRunning, Running: true, UptimeSec: 3*3600 + 12*60}, "Running, up 3h 12m", "", "Active", iconOK},
		{Status{Level: lvGame, Running: true, Hero: "stall"}, "Running, hero stall", "", "Active", iconOK},
		{Status{Level: lvAttention, Running: true, Attention: 2}, "Needs attention (2)", "", "NeedsAttention", iconAttention},
		{Status{Level: lvAttention, Running: true, Hero: "death"}, "Needs attention: the hero died", "", "NeedsAttention", iconAttention},
		{Status{Level: lvStopped}, "Not running", "", "Passive", iconIdle},
		{Status{Level: lvCrashed}, "Not running (crashed)", "", "NeedsAttention", iconError},
	} {
		m := buildModel(c.s, "linux", autostartInfo{})
		if got := rowOf(t, m, mStatus).Label; got != c.line {
			t.Errorf("%s: line %q want %q", c.s.Level, got, c.line)
		}
		if m.State.Status != c.stat || m.State.Icon != c.icon || m.State.Level != c.s.Level {
			t.Errorf("%s: state %+v", c.s.Level, m.State)
		}
	}
}

func TestModelAutostartToggleReflectsState(t *testing.T) {
	off := rowOf(t, buildModel(Status{Level: lvStopped}, "linux", autostartInfo{Known: true}), mAutostart)
	on := rowOf(t, buildModel(Status{Level: lvStopped}, "linux", autostartInfo{Known: true, On: true}), mAutostart)
	if off.Checked || strings.Join(off.Action.Argv, " ") != "autostart on" || !on.Checked || strings.Join(on.Action.Argv, " ") != "autostart off" || off.Type != "check" {
		t.Errorf("off %+v on %+v", off, on)
	}
}

func TestModelCommandJSON(t *testing.T) {
	d, data, _ := bgDeps(t)
	d.GOOS = "linux"
	d.Home = t.TempDir()
	d.Getenv = func(k string) string {
		if k == "XDG_CONFIG_HOME" {
			return filepath.Join(d.Home, "cfg")
		}
		return ""
	}
	d, out, _ := sub(d)
	if rc := cmdTray(context.Background(), d, data, 0, []string{"model", "--json"}); rc != exitOK {
		t.Fatal(rc)
	}
	var m TrayModel
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if m.Schema != 1 || m.GOOS != "linux" || rowOf(t, m, mAutostart).Checked || rowOf(t, m, mStart).Action.Argv[0] != "--background" {
		t.Errorf("%+v", m)
	}
	if strings.Contains(out.String(), "token") {
		t.Error("the model never carries the token")
	}
	// autostart on -> the model says checked
	e := d.autostartEnvFor(data)
	if err := e.set(true); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	cmdTray(context.Background(), d, data, 0, []string{"model", "--json"})
	m = TrayModel{}
	_ = json.Unmarshal(out.Bytes(), &m)
	if !rowOf(t, m, mAutostart).Checked {
		t.Error("autostart is on but the model says off")
	}
	out.Reset()
	if rc := cmdTray(context.Background(), d, data, 0, []string{"model"}); rc != exitOK || !strings.Contains(out.String(), "[x] Start at login") {
		t.Errorf("human form: %s", out)
	}
	if rc := cmdTray(context.Background(), d, data, 0, []string{"model", "--x"}); rc != exitSetup {
		t.Error("unknown flag")
	}
}

func TestRunActionStopLogsQuit(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.PidAlive = func(p int) bool { return p == 4242 }
	_, _ = sp.spawn("x", nil, "")
	var opened []string
	d.Open = func(u string) { opened = append(opened, u) }
	a := &trayApp{D: d, Data: data, Grace: 1}
	if !a.RunAction(context.Background(), &ModelAction{Local: "quit"}) || a.RunAction(context.Background(), &ModelAction{OpenPath: "logs"}) {
		t.Error("only quit ends the tray")
	}
	if len(opened) != 1 || !strings.HasSuffix(opened[0], "logs") {
		t.Errorf("logs: %v", opened)
	}
	a.RunAction(context.Background(), &ModelAction{OpenPath: "../x"})
	if len(opened) != 1 {
		t.Error("a path outside the data folder opened")
	}
	a.RunAction(context.Background(), buildModel(Status{Level: lvRunning, Running: true}, "linux", autostartInfo{}).item(mStop).Action)
	waitFor(t, func() bool { _, err := os.Stat(filepath.Join(data, stopRequestFile)); return err == nil })
}

func TestPersistentTrayStaysWithoutALauncher(t *testing.T) {
	d, data, _ := bgDeps(t)
	a := &trayApp{D: d, Data: data, Persist: true}
	a.started = d.clock().Add(-2 * trayGiveUp)
	for i := 0; i < 5; i++ {
		if _, more := a.Tick(); !more {
			t.Fatal("a persistent tray ended")
		}
	}
}

func TestPersistentTrayEndsOnTrayOff(t *testing.T) {
	d, data, _ := bgDeps(t)
	d, _, _ = sub(d)
	a := &trayApp{D: d, Data: data, Persist: true}
	if _, more := a.Tick(); !more {
		t.Fatal("ended while on")
	}
	if rc := cmdTray(context.Background(), d, data, 0, []string{"off"}); rc != exitOK {
		t.Fatal(rc)
	}
	if _, more := a.Tick(); more {
		t.Error("didle tray off must end a running tray")
	}
}
