package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIconAndItemsFollowTheLevel(t *testing.T) {
	for lv, want := range map[string]string{lvRunning: iconOK, lvGame: iconOK, lvAttention: iconAttention, lvUnresponsive: iconAttention,
		lvCrashed: iconError, lvStopped: iconIdle, lvStarting: iconIdle, lvStopping: iconIdle} {
		if got := iconFor(lv); got != want {
			t.Errorf("%s: icon %s want %s", lv, got, want)
		}
	}
	if tip := trayTip(Status{Level: lvAttention, Attention: 2, Summary: "x"}); !strings.Contains(tip, "needs you (2)") {
		t.Errorf("tip %q", tip)
	}
	if got := trayTip(Status{Summary: strings.Repeat("é", 300)}); len([]rune(got)) > trayTipMax {
		t.Errorf("tip too long: %d", len([]rune(got)))
	}
}

func TestTrayAppEndsWithTheLauncher(t *testing.T) {
	d, data, _ := bgDeps(t)
	d.PidAlive = func(p int) bool { return p == 4242 }
	a := &trayApp{D: d, Data: data}
	if _, more := a.Tick(); !more {
		t.Fatal("a tray started before the launcher gave up at once")
	}
	sp := &spawnRec{pid: 4242, data: data}
	_, _ = sp.spawn("x", nil, "")
	if s, more := a.Tick(); !more || !s.Running || a.seenPID != 4242 {
		t.Fatalf("running: %+v more %v", s, more)
	}
	_ = os.Remove(filepath.Join(data, "state.json")) // a clean stop removes it
	if _, more := a.Tick(); !more {
		t.Error("ended on the first stopped poll")
	}
	if _, more := a.Tick(); more {
		t.Error("kept running after the launcher was gone")
	}
}

func TestTrayAppYieldsToAnotherLauncher(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.PidAlive = func(p int) bool { return p == 4242 || p == 7 }
	_, _ = sp.spawn("x", nil, "")
	a := &trayApp{D: d, Data: data}
	a.Tick()
	sp.pid = 7
	_, _ = sp.spawn("x", nil, "")
	if _, more := a.Tick(); more {
		t.Error("a tray kept running for a launcher it does not belong to")
	}
}

func TestTraySettingAndOptOut(t *testing.T) {
	d, data, _ := bgDeps(t)
	d, out, _ := sub(d)
	_ = os.MkdirAll(data, 0o700)
	if set, _ := LoadSettings(filepath.Join(data, "didle.json")); !trayEnabled(set, nil) {
		t.Error("the tray is not on by default")
	}
	if rc := cmdTray(context.Background(), d, data, 0, []string{"off"}); rc != exitOK {
		t.Fatal(rc)
	}
	set, _ := LoadSettings(filepath.Join(data, "didle.json"))
	if trayEnabled(set, nil) {
		t.Error("didle tray off did not turn it off")
	}
	if !trayEnabled(Settings{}, func(string) string { return "" }) || trayEnabled(Settings{}, func(string) string { return "1" }) {
		t.Error("DIDLE_NO_TRAY")
	}
	if rc := cmdTray(context.Background(), d, data, 0, []string{"status"}); rc != exitOK || !strings.Contains(out.String(), "tray icon off") {
		t.Errorf("status: %s", out)
	}
}

// The launcher starts the helper on Windows only, and not when the setting or the environment says no.
func TestLauncherStartsTheTrayOnWindowsAndMac(t *testing.T) {
	for _, c := range []struct {
		goos, env string
		want      int
	}{{"windows", "", 1}, {"windows", "1", 0}, {"darwin", "", 1}, {"darwin", "1", 0}, {"linux", "", 0}} {
		d, _, _, _, game := setupMachine(t)
		root := filepath.Dir(d.Exe)
		data := filepath.Join(root, "data")
		if c.goos == "windows" {
			for _, f := range []string{"bin/d2bot.exe", "bin/d2dview.exe", "d2d/d2d.exe", "didle.exe"} {
				writeFile(t, filepath.Join(root, f), "x", 0o755)
			}
			d.Exe = filepath.Join(root, "didle.exe")
		}
		d.GOOS = c.goos
		started := 0
		d.StartTray = func(string, string) { started++ }
		env := c.env
		g := d.Getenv
		d.Getenv = func(k string) string {
			if k == "DIDLE_NO_TRAY" {
				return env
			}
			return g(k)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan int, 1)
		go func() { done <- run(ctx, []string{"--console", "--game", game, "--name", "Zapp", "--class", "4"}, d) }()
		waitFor(t, func() bool { _, err := os.Stat(filepath.Join(data, "state.json")); return err == nil })
		cancel()
		<-done
		if started != c.want {
			t.Errorf("%s env %q: tray started %d times, want %d", c.goos, c.env, started, c.want)
		}
	}
}
