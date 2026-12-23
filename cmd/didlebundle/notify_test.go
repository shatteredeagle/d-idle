package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/watch"
)

type noteRec struct {
	mu    sync.Mutex
	calls []string
	err   error
}

func (r *noteRec) start(name string, args, env []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, name+" "+strings.Join(args, " ")+" | "+strings.Join(env, ";"))
	return r.err
}

func (r *noteRec) n() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.calls) }

func testNotifier(goos string, p *NotifyPrefs) (*Notifier, *noteRec, *fclock) {
	rec := &noteRec{}
	clk := &fclock{t: time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)}
	return &Notifier{GOOS: goos, Prefs: p, Start: rec.start, Look: func(string) (string, error) { return "/usr/bin/notify-send", nil }, Now: clk.Now}, rec, clk
}

func TestNoticeDefaults(t *testing.T) {
	var nilPrefs *NotifyPrefs
	for kind, want := range map[string]bool{"crash": true, "update-ready": true, "hero-died": true, "needs-attention": true, "vault-full": true, "game-files": false, "nope": false} {
		if got := nilPrefs.Enabled(kind); got != want {
			t.Errorf("default %s = %v", kind, got)
		}
	}
	p := &NotifyPrefs{Events: map[string]bool{"hero-died": true, "crash": false}}
	if !p.Enabled("hero-died") || p.Enabled("crash") || !p.Enabled("update-ready") {
		t.Error("per-kind override")
	}
	p.Off = true
	if p.Enabled("hero-died") || p.Enabled("update-ready") {
		t.Error("master switch")
	}
	if err := (&NotifyPrefs{Events: map[string]bool{"typo": true}}).Validate(); err == nil || !strings.Contains(err.Error(), "typo") || !strings.Contains(err.Error(), "hero-died") {
		t.Errorf("validate: %v", err)
	}
}

func TestSettingsNotifyRoundTrip(t *testing.T) {
	f := filepath.Join(t.TempDir(), "didle.json")
	in := Settings{Game: "/g", Name: "Zapp", Notify: &NotifyPrefs{Off: false, Events: map[string]bool{"hero-died": false}}}
	if err := SaveSettings(f, in); err != nil {
		t.Fatal(err)
	}
	out, err := LoadSettings(f)
	if err != nil || !reflect.DeepEqual(out.Notify, in.Notify) || out.Notify.Enabled("hero-died") {
		t.Fatalf("%+v %v", out.Notify, err)
	}
	// a file without the key keeps today's defaults
	if err := SaveSettings(f, Settings{Game: "/g"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); strings.Contains(string(b), "notify") {
		t.Errorf("an unset notify is written: %s", b)
	}
	old := Settings{Game: "/g", Name: "Zapp", Notify: &NotifyPrefs{Events: map[string]bool{"vault-full": true}}}
	if _, err := old.Validate(); err != nil {
		t.Errorf("a vault-full entry in an old didle.json is refused: %v", err)
	}
	bad := Settings{Game: "/g", Name: "Zapp", Notify: &NotifyPrefs{Events: map[string]bool{"x": true}}}
	if _, err := bad.Validate(); err == nil {
		t.Error("an unknown event passed Validate")
	}
}

func TestNotifyCommandPerPlatform(t *testing.T) {
	look := func(string) (string, error) { return "/usr/bin/notify-send", nil }
	name, args, env, ok := notifyCommand("linux", look, "T\nitle", "body")
	if !ok || name != "/usr/bin/notify-send" || args[len(args)-2] != "T itle" || args[len(args)-3] != "--" || len(env) != 0 {
		t.Errorf("linux: %v %v %v", name, args, ok)
	}
	// notify-send absent: skipped, silently
	if _, _, _, ok := notifyCommand("linux", func(string) (string, error) { return "", errors.New("no") }, "t", "b"); ok {
		t.Error("linux without notify-send still sends")
	}
	// Windows: the text travels in the environment, never inside the script text
	name, args, env, ok = notifyCommand("windows", nil, `a "quoted" $(Get-Date) title`, "b'ody")
	script := args[len(args)-1]
	if !ok || name != "powershell.exe" || strings.Contains(script, "quoted") || strings.Contains(script, "b'ody") || !strings.Contains(script, "WindowStyle") && !contains(args, "Hidden") {
		t.Errorf("windows: %v %v", name, args)
	}
	if len(env) != 2 || !strings.HasPrefix(env[0], "DIDLE_NOTE_TITLE=") || !strings.Contains(env[0], "$(Get-Date)") {
		t.Errorf("windows env %v", env)
	}
	if _, _, _, ok := notifyCommand("freebsd", look, "t", "b"); ok {
		t.Error("freebsd sends")
	}
	if got := clip(strings.Repeat("é", 100), 10); len([]rune(got)) != 10 {
		t.Errorf("clip %q", got)
	}
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func TestNotifierDedupeAndRateLimit(t *testing.T) {
	n, rec, clk := testNotifier("linux", &NotifyPrefs{Events: map[string]bool{"needs-attention": true}})
	if !n.Notify("crash", "1", "t", "b") || n.Notify("crash", "1", "t", "b") {
		t.Fatal("the same event is shown once")
	}
	if !n.Notify("crash", "2", "t", "b") {
		t.Error("another key is another event")
	}
	if n.Notify("game-files", "x", "t", "b") {
		t.Error("an opt-in kind that is off was shown")
	}
	clk.Add(7 * time.Hour)
	if !n.Notify("crash", "1", "t", "b") {
		t.Error("after the dedupe window it shows again")
	}
	// burst: 5 within 10 minutes, then silence, then room again
	clk.Add(24 * time.Hour)
	shown := 0
	for i := 0; i < 9; i++ {
		if n.Notify("needs-attention", string(rune('a'+i)), "t", "b") {
			shown++
		}
	}
	if shown != notifyBurstMax {
		t.Errorf("burst shown %d", shown)
	}
	clk.Add(11 * time.Minute)
	if !n.Notify("needs-attention", "zz", "t", "b") {
		t.Error("the limit does not recover")
	}
	if rec.n() != 3+notifyBurstMax+1 {
		t.Errorf("commands started: %d", rec.n())
	}
	var nilN *Notifier
	if nilN.Notify("crash", "", "", "") {
		t.Error("nil notifier")
	}
}

func TestNotifierStartErrorIsLoggedNotFatal(t *testing.T) {
	n, rec, _ := testNotifier("linux", nil)
	rec.err = errors.New("boom")
	var logged string
	n.Logf = func(f string, a ...any) { logged = f }
	if !n.Notify("crash", "k", "t", "b") || logged == "" {
		t.Errorf("logged %q", logged)
	}
}

func TestCrashNotifiesAndCleanStopDoesNot(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	rec := &noteRec{}
	d.NotifyStart = rec.start
	fr := newFake()
	l := startLauncher(t, d, fr, game)
	fr.proc("d2bot").end <- context.DeadlineExceeded
	if rc := <-l.done; rc != exitFail {
		t.Fatalf("rc %d", rc)
	}
	if rec.n() != 1 || !strings.Contains(rec.calls[0], "stopped unexpectedly") || !strings.Contains(rec.calls[0], "d2bot exited") {
		t.Fatalf("crash notice: %v", rec.calls)
	}
	// the next start finds no stale state (the crash was recorded cleanly) and a Ctrl+C stop says nothing
	l2 := startLauncher(t, d, newFake(), game)
	l2.cancel()
	<-l2.done
	if rec.n() != 1 {
		t.Errorf("a clean stop notified: %v", rec.calls)
	}
}

func TestStaleStateAtStartNotifiesCrash(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	rec := &noteRec{}
	d.NotifyStart = rec.start
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	doc := stateDoc{Schema: 2, State: stRunning, PID: 99999, Dashboard: "http://127.0.0.1:1", Started: ts(-time.Hour), Updated: ts(-time.Minute)}
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, doc)), 0o600)
	d.PidAlive = no
	l := startLauncher(t, d, newFake(), game)
	l.cancel()
	<-l.done
	if rec.n() != 1 || !strings.Contains(rec.calls[0], "without a clean stop") {
		t.Errorf("%v", rec.calls)
	}
}

func TestWrongGameFolderNotifiesOnlyWhenOptedIn(t *testing.T) {
	for _, optIn := range []bool{false, true} {
		d, _, _, _, game := setupMachine(t)
		rec := &noteRec{}
		d.NotifyStart = rec.start
		writeFile(t, filepath.Join(game, "Patch_D2.mpq"), "MPQ\x1aother", 0o644) // not the known 1.14d file
		data := filepath.Join(filepath.Dir(d.Exe), "data")
		if optIn {
			writeFile(t, filepath.Join(data, "didle.json"), `{"schema":1,"notify":{"events":{"game-files":true}}}`, 0o600)
		}
		d, _, _ = sub(d)
		if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "4"}, d); rc != exitSetup {
			t.Fatalf("rc %d", rc)
		}
		if got := rec.n(); got != map[bool]int{false: 0, true: 1}[optIn] {
			t.Errorf("opt-in %v: %d notices %v", optIn, got, rec.calls)
		}
	}
}

func TestNotifyCommand(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	rec := &noteRec{}
	d.NotifyStart = rec.start
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	_ = os.MkdirAll(data, 0o700)
	run1 := func(args ...string) (int, string, string) {
		d2, o, e := sub(d)
		rc := cmdNotify(d2, data, args)
		return rc, o.String(), e.String()
	}
	rc, out, _ := run1()
	if rc != exitOK || !strings.Contains(out, "crash") || !strings.Contains(out, "hero-died") {
		t.Fatalf("list: %d %s", rc, out)
	}
	if rc, _, _ := run1("on", "hero-died"); rc != exitOK {
		t.Fatal(rc)
	}
	set, _ := LoadSettings(filepath.Join(data, "didle.json"))
	if !set.Notify.Enabled("hero-died") || !set.Notify.Enabled("crash") {
		t.Errorf("%+v", set.Notify)
	}
	if rc, _, _ := run1("off", "crash"); rc != exitOK {
		t.Fatal(rc)
	}
	if set, _ = LoadSettings(filepath.Join(data, "didle.json")); set.Notify.Enabled("crash") {
		t.Error("off crash did not stick")
	}
	if rc, _, _ := run1("off", "all"); rc != exitOK {
		t.Fatal(rc)
	}
	if set, _ = LoadSettings(filepath.Join(data, "didle.json")); set.Notify.Enabled("hero-died") {
		t.Error("off all")
	}
	if rc, _, e := run1("on", "bogus"); rc != exitSetup || !strings.Contains(e, "not a notification kind") {
		t.Errorf("bogus: %d %s", rc, e)
	}
	if rc, out, _ := run1("test"); rc != exitOK || !strings.Contains(out, "sent") || rec.n() != 1 {
		t.Errorf("test: %d %s %v", rc, out, rec.calls)
	}
}

func TestNotifyDeskDefaultsAndPersistence(t *testing.T) {
	f := filepath.Join(t.TempDir(), "didle.json")
	if err := SaveSettings(f, Settings{Game: "/g", Name: "Zapp"}); err != nil {
		t.Fatal(err)
	}
	d := newNotifyDesk(filepath.Dir(f))
	if len(d.Events()) != 0 {
		t.Errorf("nothing stored should read as defaults: %v", d.Events())
	}
	var nilPrefs *NotifyPrefs
	for _, k := range []string{"hero-died", "needs-attention", "vault-full"} {
		if !nilPrefs.Enabled(k) {
			t.Errorf("%s not on by default", k)
		}
	}
	if err := d.SetEvent("vault-full", false); err != nil {
		t.Fatal(err)
	}
	if v, ok := d.Events()["vault-full"]; !ok || v {
		t.Errorf("toggle lost: %v", d.Events())
	}
	set, err := LoadSettings(f)
	if err != nil || set.Notify.Enabled("vault-full") || !set.Notify.Enabled("hero-died") || set.Game != "/g" {
		t.Errorf("file: %+v %v", set, err)
	}
	if err := d.SetEvent("typo", true); err == nil {
		t.Error("unknown kind accepted")
	}
}

func TestNotifyOffVaultFullCLIAndLegacy(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "didle.json")
	if err := os.WriteFile(f, []byte(`{"schema":1,"game":"/g","name":"Zapp","notify":{"events":{"hero-died":false}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	set, err := LoadSettings(f)
	if err != nil || !set.Notify.Enabled("vault-full") || set.Notify.Enabled("hero-died") {
		t.Fatalf("legacy file without vault-full must read ON: %+v %v", set.Notify, err)
	}
	var out, errb strings.Builder
	d := deps{Stdout: &out, Stderr: &errb}
	if code := cmdNotify(d, dir, []string{"off", "vault-full"}); code != exitOK {
		t.Fatalf("code %d %s", code, errb.String())
	}
	set, _ = LoadSettings(f)
	if set.Notify.Enabled("vault-full") || set.Notify.Enabled("hero-died") {
		t.Errorf("after off vault-full: %+v", set.Notify)
	}
	if v := newNotifyDesk(dir).Events(); v["vault-full"] {
		t.Errorf("desk disagrees with the CLI: %v", v)
	}
	if code := cmdNotify(d, dir, []string{"on", "vault-full"}); code != exitOK || !mustLoad(t, f).Notify.Enabled("vault-full") {
		t.Errorf("on vault-full: %d", code)
	}
}

func mustLoad(t *testing.T, f string) Settings {
	t.Helper()
	s, err := LoadSettings(f)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var _ watch.NotifyDesk = newNotifyDesk("") // the desk satisfies the dashboard's interface

func TestNotifyDeskMasterOffAndOtherKeysKept(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "didle.json")
	os.WriteFile(f, []byte(`{"schema":1,"game":"/g","name":"Zapp","update_check":true,"notify":{"off":true}}`), 0o600)
	if v := newNotifyDesk(dir).Events(); v["hero-died"] || v["vault-full"] {
		t.Errorf("master off: %v", v)
	}
	if err := newNotifyDesk(dir).SetEvent("hero-died", true); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if !strings.Contains(string(b), `"update_check": true`) || !strings.Contains(string(b), `"game": "/g"`) {
		t.Errorf("other keys lost: %s", b)
	}
	if !mustLoad(t, f).Notify.Enabled("hero-died") {
		t.Error("not switched on")
	}
}
