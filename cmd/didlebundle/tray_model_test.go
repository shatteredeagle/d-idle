package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
		if quit.Label != "Quit d.idle" {
			t.Errorf("%s: %q", goos, quit.Label)
		}
		if quit.Action.Then != "exit" || strings.Join(quit.Action.Argv, " ") != "stop" || quit.Action.Local != "" || !quit.Enabled {
			t.Errorf("%s quit must be stop then exit: %+v", goos, quit)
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

func TestPendingModelDuringStartAndStop(t *testing.T) {
	up := buildModel(Status{Level: lvRunning, Running: true}, "linux", autostartInfo{Known: true})
	p := up.withPending(pendStop)
	if rowOf(t, p, mStatus).Label != "Stopping..." || p.State.Icon != iconBusy || p.Activate != nil {
		t.Errorf("stopping: %+v", p.State)
	}
	for _, id := range []string{mStart, mStop, mOpen} {
		if rowOf(t, p, id).Enabled {
			t.Errorf("%s must be off while stopping", id)
		}
	}
	if !rowOf(t, p, mQuit).Enabled || !rowOf(t, p, mLogs).Enabled {
		t.Error("Quit and logs stay on")
	}
	if !rowOf(t, up, mStop).Enabled {
		t.Error("withPending changed the model it was given")
	}
	down := buildModel(Status{Level: lvStopped}, "darwin", autostartInfo{}).withPending(pendStart)
	if rowOf(t, down, mStatus).Label != "Starting..." || rowOf(t, down, mStart).Enabled || down.State.Icon != iconBusy {
		t.Errorf("starting: %+v", down.State)
	}
	// the launcher's own states say the same without a pending flag
	for lv, want := range map[string]string{lvStarting: "Starting...", lvStopping: "Stopping..."} {
		m := buildModel(Status{Level: lv}, "linux", autostartInfo{})
		if rowOf(t, m, mStatus).Label != want || m.State.Icon != iconBusy || rowOf(t, m, mStart).Enabled {
			t.Errorf("%s: %+v", lv, m.State)
		}
	}
	if m := buildModel(Status{Level: lvStopped}, "linux", autostartInfo{}); m.State.Icon != iconIdle || !rowOf(t, m, mStart).Enabled || rowOf(t, m, mStop).Enabled {
		t.Errorf("stopped: %+v", m.State)
	}
}

func TestTransitionPollsFastUntilSettled(t *testing.T) {
	now := time.Unix(1000, 0)
	var tr transition
	run := Status{Level: lvRunning, Running: true}
	stopped := Status{Level: lvStopped}
	if tr.interval(run, now) != trayPoll {
		t.Fatal("idle poll is the slow one")
	}
	tr.begin(pendStop, now)
	if tr.interval(run, now.Add(time.Second)) != traySettleEvery {
		t.Error("500 ms after a click")
	}
	if k, _ := tr.current(Status{Level: lvStopping}, now.Add(time.Second)); k != pendStop {
		t.Error("still stopping")
	}
	if tr.interval(stopped, now.Add(2*time.Second)) != trayPoll {
		t.Error("settled: back to the slow poll")
	}
	if k, _ := tr.current(run, now.Add(3*time.Second)); k != "" {
		t.Error("a settled transition must not come back")
	}
	// a start that never settles is dropped after 30 s
	tr.begin(pendStart, now)
	if tr.interval(stopped, now.Add(traySettleMax-time.Second)) != traySettleEvery {
		t.Error("still waiting at 29 s")
	}
	if tr.interval(stopped, now.Add(traySettleMax)) != trayPoll {
		t.Error("gave up at 30 s")
	}
}

func TestQuitStopsThenExits(t *testing.T) {
	d, data, sp := bgDeps(t)
	// the fake launcher goes away once a stop is requested, like the real one after its ordered stop
	// The stop only completes once the test has read the busy state: otherwise the stop goroutine can finish and clear
	// the pending transition before State runs (the nightly flake).
	hold := make(chan struct{})
	d.PidAlive = func(p int) bool {
		if _, err := os.Stat(filepath.Join(data, stopRequestFile)); err != nil {
			return p == 4242
		}
		<-hold
		return false
	}
	_, _ = sp.spawn("x", nil, "")
	exited := make(chan struct{}, 1)
	a := &trayApp{D: d, Data: data, Grace: 1, OnExit: func() { exited <- struct{}{} }}
	q := buildModel(Status{Level: lvRunning, Running: true}, "windows", autostartInfo{}).item(mQuit).Action
	if a.RunAction(context.Background(), q) {
		t.Fatal("the tray must not end before the stop has finished")
	}
	if s := a.State(Status{Level: lvRunning, Running: true}); s.Icon != iconBusy {
		t.Errorf("Quit shows the busy icon at once: %+v", s)
	}
	close(hold)
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		t.Fatal("Quit did not end the tray after the stop")
	}
	if _, err := os.Stat(filepath.Join(data, stopRequestFile)); err != nil {
		t.Error("Quit must go through the same stop request as Stop")
	}
}

func TestQuitStaysWhenStopFails(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.PidAlive = func(p int) bool { return p == 4242 }
	_, _ = sp.spawn("x", nil, "")
	exited := false
	fire := make(chan time.Time)
	a := &trayApp{D: d, Data: data, Grace: 1, OnExit: func() { exited = true }, After: func(time.Duration) <-chan time.Time { return fire }}
	a.tr.begin(pendStop, d.clock())
	done := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { a.stopAndExit(ctx, []string{"stop"}); close(done) }()
	fire <- time.Time{} // the bounded wait ran out while the launcher still runs
	<-done
	cancel()
	a.stopRun.Wait() // the abandoned stop run still writes into the data dir; join it before TempDir cleanup
	if exited {
		t.Fatal("the tray left although d.idle was still running")
	}
	m := a.Model()
	if l := rowOf(t, m, mStatus).Label; !strings.Contains(l, "Could not stop") || strings.Contains(strings.ToLower(l), "terminal") {
		t.Errorf("status line: %q", l)
	}
}

func TestQuitWithNothingRunningExitsAtOnce(t *testing.T) {
	d, data, _ := bgDeps(t)
	exited := make(chan struct{}, 1)
	a := &trayApp{D: d, Data: data, OnExit: func() { exited <- struct{}{} }}
	a.stopAndExit(context.Background(), []string{"stop"})
	select {
	case <-exited:
	default:
		t.Error("nothing to stop: Quit must leave at once")
	}
}

func TestModelPendingFlag(t *testing.T) {
	d, data, _ := bgDeps(t)
	d, out, _ := sub(d)
	cmdTray(context.Background(), d, data, 0, []string{"model", "--json", "--pending", "start"})
	var m TrayModel
	_ = json.Unmarshal(out.Bytes(), &m)
	if rowOf(t, m, mStatus).Label != "Starting..." || m.Settled {
		t.Errorf("pending start on a stopped d.idle: %+v", m.State)
	}
	out.Reset()
	cmdTray(context.Background(), d, data, 0, []string{"model", "--json", "--pending", "stop"})
	m = TrayModel{}
	_ = json.Unmarshal(out.Bytes(), &m)
	if !m.Settled || rowOf(t, m, mStatus).Label != "Not running" {
		t.Errorf("stop is settled when nothing runs: %+v", m)
	}
}
