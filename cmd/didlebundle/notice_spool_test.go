package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// macFixture is a fake app support folder with a fake helper, and a data folder.
func macFixture(t *testing.T) (d deps, data string, helper string) {
	t.Helper()
	sup := t.TempDir()
	data = filepath.Join(sup, "data")
	exe := filepath.Join(sup, "bundle", "didle")
	helper = filepath.Join(sup, "d.idle-menubar")
	if err := os.WriteFile(helper, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	clk := &fclock{t: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)}
	d = deps{Exe: exe, Getenv: func(string) string { return "" }, GOOS: "darwin", Now: clk.Now}
	return d, data, helper
}

func darwinNotifier(d deps, data string, set Settings) (*Notifier, *noteRec) {
	rec := &noteRec{}
	usable, spool := helperHooks(d, set, data)
	return &Notifier{GOOS: "darwin", Prefs: set.Notify, Start: rec.start, Look: func(n string) (string, error) { return "/usr/bin/" + n, nil },
		Now: d.clock, Helper: usable, Spool: spool}, rec
}

func spooled(t *testing.T, data string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(data, noticeDirName, "*.json"))
	return m
}

func TestNoticeViaHelper(t *testing.T) {
	d, data, helper := macFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(helper), "menubar-path"), []byte(helper+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n, rec := darwinNotifier(d, data, Settings{})
	title, body := `He said "hi" \ $(rm)`, "-body\nline2"
	if !n.Notify("hero-died", "k", title, body) {
		t.Fatal("not sent")
	}
	if rec.n() != 0 {
		t.Errorf("osascript was started although the helper is there: %v", rec.calls)
	}
	files := spooled(t, data)
	if len(files) != 1 {
		t.Fatalf("spool files: %v", files)
	}
	// Windows has no POSIX permission bits (os.Stat reports 0666/0777); the spool
	// is only used by the macOS helper, so the mode check is Unix only.
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(files[0])
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("mode %v", fi.Mode().Perm())
		}
		di, _ := os.Stat(filepath.Join(data, noticeDirName))
		if di.Mode().Perm() != 0o700 {
			t.Errorf("dir mode %v", di.Mode().Perm())
		}
	}
	var got spooledNotice
	b, _ := os.ReadFile(files[0])
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != title || got.Body != "-body line2" || got.Time != d.clock().Unix() {
		t.Errorf("content %+v", got)
	}
	if m, _ := filepath.Glob(filepath.Join(data, noticeDirName, "*.tmp")); len(m) != 0 {
		t.Errorf("temp files left: %v", m)
	}
	// dedupe and the settings still apply
	if n.Notify("hero-died", "k", title, body) || len(spooled(t, data)) != 1 {
		t.Error("the same event was spooled twice")
	}
	off := &NotifyPrefs{Events: map[string]bool{"hero-died": false}}
	n2, _ := darwinNotifier(d, data, Settings{Notify: off})
	if n2.Notify("hero-died", "x", "t", "b") || len(spooled(t, data)) != 1 {
		t.Error("a switched-off kind was spooled")
	}
}

func TestNoticeFallsBackToOsascript(t *testing.T) {
	title, body := `a "b" \ $(c)`, "x"
	check := func(name string, d deps, data string, set Settings) {
		t.Helper()
		n, rec := darwinNotifier(d, data, set)
		if !n.Notify("crash", "k", title, body) {
			t.Fatalf("%s: not sent", name)
		}
		if rec.n() != 1 || !strings.HasPrefix(rec.calls[0], "/usr/bin/osascript ") {
			t.Fatalf("%s: calls %v", name, rec.calls)
		}
		if strings.Contains(rec.calls[0], "display notification (item 2 of argv) with title (item 1 of argv) -e end run") && strings.Contains(strings.SplitN(rec.calls[0], " end run", 2)[0], "$(c)") {
			t.Errorf("%s: text inside the script", name)
		}
		if len(spooled(t, data)) != 0 {
			t.Errorf("%s: spooled", name)
		}
	}
	d, data, helper := macFixture(t)
	check("no path file", d, data, Settings{})
	if err := os.WriteFile(filepath.Join(filepath.Dir(helper), "menubar-path"), []byte(filepath.Join(filepath.Dir(helper), "gone")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check("helper missing", d, data, Settings{})
	if err := os.WriteFile(filepath.Join(filepath.Dir(helper), "menubar-path"), []byte(helper+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	off := false
	check("tray off", d, data, Settings{Tray: &off})
	d.Getenv = func(k string) string {
		if k == "DIDLE_NO_TRAY" {
			return "1"
		}
		return ""
	}
	check("DIDLE_NO_TRAY", d, data, Settings{})
}

func TestNoticeEnvOverridesPathAndStartsHelper(t *testing.T) {
	d, data, helper := macFixture(t)
	d.Getenv = func(k string) string {
		if k == "DIDLE_MENUBAR" {
			return helper
		}
		return ""
	}
	var started []string
	d.StartTray = func(exe, dd string) { started = append(started, exe+"|"+dd) }
	n, rec := darwinNotifier(d, data, Settings{})
	if !n.Notify("crash", "k", "t", "b") || rec.n() != 0 || len(spooled(t, data)) != 1 {
		t.Fatalf("env override: %v %v", rec.calls, spooled(t, data))
	}
	if len(started) != 1 || started[0] != d.Exe+"|"+data {
		t.Errorf("helper not started when no lock is held: %v", started)
	}
}

func TestSpoolPrunesOldFiles(t *testing.T) {
	data := t.TempDir()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	dir := filepath.Join(data, noticeDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old, fresh := filepath.Join(dir, "old.json"), filepath.Join(dir, "fresh.json")
	for _, f := range []string{old, fresh} {
		if err := os.WriteFile(f, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(old, now.Add(-2*time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(fresh, now.Add(-time.Minute), now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := spoolNotice(data, now, "t", "b"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("old spool file kept")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Error("fresh spool file removed")
	}
	if len(spooled(t, data)) != 2 {
		t.Errorf("files: %v", spooled(t, data))
	}
}
