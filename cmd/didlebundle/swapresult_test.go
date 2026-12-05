package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/didleupdate"
)

// helperBundle is an empty bundle folder: a helper run on it has nothing staged, so its swap fails (the same exit
// path as a held file, without needing a real release). Cross-platform.
func helperBundle(t *testing.T) (deps, string, *sbuf) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	errb := &sbuf{}
	d := deps{Stdout: &sbuf{}, Stderr: errb, Getenv: func(string) string { return "" }, Tmp: t.TempDir(), Exe: filepath.Join(root, "didle")}
	return d, root, errb
}

func readResult(t *testing.T, root string) swapResult {
	t.Helper()
	b, err := os.ReadFile(swapResultPath(root))
	if err != nil {
		t.Fatalf("no result file: %v", err)
	}
	var r swapResult
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFailedHelperWritesResultFile(t *testing.T) {
	d, root, _ := helperBundle(t)
	if rc := helperMain(d, root, runtime.GOOS, false); rc != exitFail {
		t.Fatalf("rc %d", rc)
	}
	r := readResult(t, root)
	if r.OK || r.Op != "update" || r.Step != "swap" || r.Error == "" || r.At == "" || r.Kept == "" || r.Schema != 1 {
		t.Fatalf("%+v", r)
	}
	n := lastSwapNotice(didleupdate.OSFS{}, root)
	for _, want := range []string{"did not finish", r.Error, "intact", "--clean-update", "--update"} {
		if !strings.Contains(n, want) {
			t.Errorf("notice lacks %q:\n%s", want, n)
		}
	}
}

func TestFailedRollbackHelperSaysRollback(t *testing.T) {
	d, root, _ := helperBundle(t)
	helperMain(d, root, runtime.GOOS, true)
	if r := readResult(t, root); r.Op != "rollback" || r.OK {
		t.Fatalf("%+v", r)
	}
	if n := lastSwapNotice(didleupdate.OSFS{}, root); !strings.Contains(n, "last rollback did not finish") {
		t.Error(n)
	}
}

func TestNoticeFromHeldFileAndHalfRollback(t *testing.T) {
	root := t.TempDir()
	u := &updater{root: root, fs: didleupdate.OSFS{}, d: deps{Now: func() time.Time { return time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC) }}}
	if err := u.writeSwapResult(swapResult{Op: "update", Step: "swap", From: "0.1.0", To: "0.2.0",
		Error: "rename d2d: The process cannot access the file because it is being used by another process.", Kept: keptNote(nil)}); err != nil {
		t.Fatal(err)
	}
	n := lastSwapNotice(u.fs, root)
	if !strings.Contains(n, "0.1.0 -> 0.2.0") || !strings.Contains(n, "2026-12-05T12:00:00Z") || !strings.Contains(n, "Close Explorer") {
		t.Errorf("%s", n)
	}
	if got := keptNote(errString("x: rollback incomplete, will finish at next start: y")); !strings.Contains(got, "next start") {
		t.Error(got)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestNoNoticeWhenOKOrAbsent(t *testing.T) {
	root := t.TempDir()
	if n := lastSwapNotice(didleupdate.OSFS{}, root); n != "" {
		t.Error(n)
	}
	u := &updater{root: root, fs: didleupdate.OSFS{}, d: deps{}}
	if err := u.writeSwapResult(swapResult{Op: "update", OK: true}); err != nil {
		t.Fatal(err)
	}
	if n := lastSwapNotice(u.fs, root); n != "" {
		t.Error(n)
	}
	u.clearSwapResult()
	if _, err := os.Stat(swapResultPath(root)); err == nil {
		t.Error("clearSwapResult left the file")
	}
	// a damaged file is reported, not ignored
	os.WriteFile(swapResultPath(root), []byte("{"), 0o600)
	if n := lastSwapNotice(u.fs, root); !strings.Contains(n, "cannot be read") {
		t.Error(n)
	}
}

func TestHelperPIDParsing(t *testing.T) {
	for name, want := range map[string]int{"didle-swap-123": 123, "didle-swap-4567.exe": 4567} {
		if pid, ok := helperPID(name); !ok || pid != want {
			t.Errorf("%s: %d %v", name, pid, ok)
		}
	}
	for _, name := range []string{"didle-swap-", "didle-swap-x.exe", "didle-swap-0", "other-123", "didle-swap--5"} {
		if _, ok := helperPID(name); ok {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestCleanSwapHelpers(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	mk := func(name string, age time.Duration) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	mk("didle-swap-100.exe", time.Hour)                   // old, launcher gone: removed
	mk("didle-swap-200.exe", time.Hour)                   // old, pid 200 alive: kept
	mk("didle-swap-300.exe", time.Minute)                 // young: kept even though its pid is gone
	mk("didle-swap-400.exe", 48*time.Hour)                // very old, pid reused by another process: removed
	mk("notes-100.txt", 48*time.Hour)                     // not ours
	mk("didle-swap-abc.exe", 48*time.Hour)                // no pid in the name
	os.Mkdir(filepath.Join(dir, "didle-swap-500"), 0o755) // a folder is never touched
	alive := func(p int) bool { return p == 200 || p == 400 }
	got := cleanSwapHelpers(dir, now, alive)
	want := map[string]bool{"didle-swap-100.exe": true, "didle-swap-400.exe": true}
	if len(got) != len(want) {
		t.Fatalf("removed %v", got)
	}
	for _, n := range got {
		if !want[n] {
			t.Errorf("removed %s", n)
		}
	}
	for _, keep := range []string{"didle-swap-200.exe", "didle-swap-300.exe", "notes-100.txt", "didle-swap-abc.exe", "didle-swap-500"} {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Errorf("%s was removed", keep)
		}
	}
	if got := cleanSwapHelpers(filepath.Join(dir, "nope"), now, alive); got != nil {
		t.Error(got)
	}
}

func TestIsHelperCopyOnlyInTemp(t *testing.T) {
	tmp, other := t.TempDir(), t.TempDir()
	if !isHelperCopy(filepath.Join(tmp, "didle-swap-9.exe"), tmp) {
		t.Error("temp copy refused")
	}
	if isHelperCopy(filepath.Join(other, "didle-swap-9.exe"), tmp) || isHelperCopy(filepath.Join(tmp, "didle.exe"), tmp) || isHelperCopy("x", "") {
		t.Error("a file that is not a temp helper copy was accepted")
	}
}

// Unix fixture (shell launchers): the whole chain through run() and the helper, with the real files.
func TestSuccessfulHelperClearsOldFailureAndRunPrintsIt(t *testing.T) {
	e := newUpdEnv(t, okScript)
	u := newUpdater(e.d, e.root, filepath.Join(e.root, "data"), Settings{}, "linux")
	if err := u.writeSwapResult(swapResult{Op: "update", Step: "swap", Error: "boom", Kept: keptNote(nil)}); err != nil {
		t.Fatal(err)
	}
	if rc := e.run("--update", "--check"); rc != exitOK && !strings.Contains(e.errb.String(), "did not finish") {
		t.Fatalf("rc %d", rc)
	}
	if !strings.Contains(e.errb.String(), "the last update did not finish") || !strings.Contains(e.errb.String(), "boom") {
		t.Fatalf("a start does not print the failure: %q", e.errb)
	}
	e.errb.b.Reset()
	e.run("status", "--json")
	if !strings.Contains(e.errb.String(), "--clean-update") || strings.Contains(e.out.String(), "did not finish") {
		t.Fatalf("status: stderr %q stdout %q", e.errb, e.out)
	}
	if rc := e.run("--update"); rc != exitOK {
		t.Fatal(e.errb)
	}
	if rc := helperMain(e.d, e.root, "linux", false); rc != exitOK {
		t.Fatal(e.errb)
	}
	if _, err := os.Stat(swapResultPath(e.root)); err == nil {
		t.Error("a successful swap left the failure record")
	}
}
