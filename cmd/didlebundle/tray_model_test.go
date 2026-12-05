package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func item(t *testing.T, m Model, id string) ModelItem {
	t.Helper()
	for _, it := range m.Items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("no item %q in %+v", id, m.Items)
	return ModelItem{}
}

func TestModelEntriesFollowTheStatus(t *testing.T) {
	for _, c := range []struct {
		name                     string
		s                        Status
		start, stop, open, badge bool
		icon, line               string
	}{
		{"stopped", Status{Level: lvStopped, Summary: "not running"}, true, false, false, false, iconIdle, "Not running"},
		{"running", Status{Level: lvRunning, Running: true, UptimeSec: 7500}, false, true, true, false, iconOK, "Running - up 2h 5m"},
		{"hero stalled", Status{Level: lvGame, Running: true, Hero: "stall", UptimeSec: 90}, false, true, true, false, iconOK, "Running (hero stall) - up 1m"},
		{"attention", Status{Level: lvAttention, Running: true, Attention: 2, UptimeSec: 5}, false, true, true, true, iconAttention, "Needs attention (2) - up 5s"},
		{"stopping", Status{Level: lvStopping, Running: true, UptimeSec: 9}, false, false, true, false, iconIdle, "Stopping (saving the hero)"},
		{"starting", Status{Level: lvStarting, Running: true}, false, true, true, false, iconIdle, "Starting"},
		{"crashed", Status{Level: lvCrashed}, true, false, false, true, iconError, "Needs attention: stopped unexpectedly"},
	} {
		m := buildModel(c.s, true, false)
		if item(t, m, trayItemStart).Enabled != c.start || item(t, m, trayItemStop).Enabled != c.stop ||
			item(t, m, trayItemOpen).Enabled != c.open || m.Badge != c.badge || m.Icon != c.icon {
			t.Errorf("%s: %+v", c.name, m)
		}
		if got := item(t, m, trayItemStatus); got.Label != c.line || got.Enabled {
			t.Errorf("%s: status line %+v want %q (disabled)", c.name, got, c.line)
		}
		if !item(t, m, trayItemLogs).Enabled || !item(t, m, trayItemHide).Enabled {
			t.Errorf("%s: logs and quit are always on", c.name)
		}
	}
	m := buildModel(Status{Level: lvStopped}, true, true)
	if !item(t, m, trayItemAutostart).Checked || buildModel(Status{}, true, false).Items[8].Checked {
		t.Error("the login toggle does not reflect autostart")
	}
	if l := item(t, m, trayItemHide).Label; !strings.Contains(l, "keeps running") || !strings.Contains(l, "Stop") {
		t.Errorf("quit item must say it does not stop d.idle: %q", l)
	}
	if strings.Contains(strings.ToLower(item(t, m, trayItemStatus).Label), "token") {
		t.Error("token in the model")
	}
}

func darwinDeps(t *testing.T) (deps, string, *spawnRec) {
	d, data, sp := bgDeps(t)
	d.GOOS = "darwin"
	d.Home = t.TempDir()
	d.Spawn = sp.spawn
	return d, data, sp
}

func TestTrayModelJSONAndOptOut(t *testing.T) {
	d, data, _ := darwinDeps(t)
	d, out, _ := sub(d)
	if rc := cmdTray(context.Background(), d, data, 0, false, []string{"model", "--json"}); rc != exitOK {
		t.Fatal(rc)
	}
	var m Model
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if m.Schema != 1 || !m.Enabled || m.Level != lvStopped || !item(t, m, trayItemStart).Enabled || item(t, m, trayItemAutostart).Checked {
		t.Errorf("stopped model: %+v", m)
	}
	// opt out: the setting, and DIDLE_NO_TRAY
	d.Getenv = func(k string) string {
		if k == "DIDLE_NO_TRAY" {
			return "1"
		}
		return ""
	}
	out.Reset()
	cmdTray(context.Background(), d, data, 0, false, []string{"model", "--json"})
	_ = json.Unmarshal(out.Bytes(), &m)
	if m.Enabled {
		t.Error("DIDLE_NO_TRAY did not disable the model")
	}
	d.Getenv = func(string) string { return "" }
	cmdTray(context.Background(), d, data, 0, false, []string{"off"})
	out.Reset()
	cmdTray(context.Background(), d, data, 0, false, []string{"model", "--json"})
	m = Model{}
	_ = json.Unmarshal(out.Bytes(), &m)
	if m.Enabled {
		t.Error("tray off did not disable the model")
	}
}

func TestTrayDoAutostartToggleAndStop(t *testing.T) {
	d, data, _ := darwinDeps(t)
	d, out, errb := sub(d)
	ctx := context.Background()
	if rc := cmdTray(ctx, d, data, 0, false, []string{"do", "autostart"}); rc != exitOK || !strings.Contains(out.String(), "autostart is on") {
		t.Fatalf("on: %d %s %s", rc, out, errb)
	}
	if !autostartOn(d, data, false) {
		t.Fatal("not on")
	}
	cmdTray(ctx, d, data, 0, false, []string{"model", "--json"})
	if !strings.Contains(out.String(), `"checked":true`) {
		t.Errorf("model does not show the toggle: %s", out)
	}
	if rc := cmdTray(ctx, d, data, 0, false, []string{"do", "autostart"}); rc != exitOK || autostartOn(d, data, false) {
		t.Fatal("did not toggle off")
	}
	if rc := cmdTray(ctx, d, data, 0, false, []string{"do", "stop"}); rc != exitStopped {
		t.Errorf("stop when nothing runs: %d", rc)
	}
	if rc := cmdTray(ctx, d, data, 0, false, []string{"do", "open"}); rc != exitStopped {
		t.Errorf("open when nothing runs: %d", rc)
	}
	for _, bad := range [][]string{{"do"}, {"do", "hide"}, {"do", "nope"}} {
		if rc := cmdTray(ctx, d, data, 0, false, bad); rc != exitSetup {
			t.Errorf("%v: rc %d", bad, rc)
		}
	}
}

func TestTrayDoStart(t *testing.T) {
	// no game folder and hero yet: the first-run page, as a double-click does
	d, data, sp := darwinDeps(t)
	sp.data = ""
	d, _, errb := sub(d)
	if rc := cmdTray(context.Background(), d, data, 0, false, []string{"do", "start"}); rc != exitOK {
		t.Fatalf("rc %d %s", rc, errb)
	}
	if !reflect.DeepEqual(sp.args, []string{"--data", data, "--setup", "--open"}) || filepath.Base(sp.log) != "app.log" {
		t.Errorf("spawn %v %q", sp.args, sp.log)
	}
}

func TestTrayOnStartsTheHelperOnMacOnly(t *testing.T) {
	for goos, want := range map[string]int{"darwin": 1, "linux": 0} {
		d, data, _ := darwinDeps(t)
		d.GOOS = goos
		n := 0
		d.StartTray = func(string, string) { n++ }
		d, out, _ := sub(d)
		_ = os.MkdirAll(data, 0o700)
		if rc := cmdTray(context.Background(), d, data, 0, false, []string{"on"}); rc != exitOK || n != want {
			t.Errorf("%s: rc %d started %d want %d (%s)", goos, rc, n, want, out)
		}
	}
}
