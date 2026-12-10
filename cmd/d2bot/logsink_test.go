package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/logx"
)

func TestOpsLogReadsFileTail(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bot.log")
	os.WriteFile(p, []byte("{\"msg\":\"tick a\"}\n{\"msg\":\"status\"}\n{\"msg\":\"tick b\"}\n"), 0o644)
	var out bytes.Buffer
	code, err := opsMain([]string{"log", "--file", p, "--tail", "1", "--grep", "tick"}, &out)
	if err != nil || code != 0 || strings.TrimSpace(out.String()) != `{"msg":"tick b"}` {
		t.Fatalf("code=%d err=%v out=%q", code, err, out.String())
	}
	if code, _ := opsMain([]string{"log", "--file", p + ".none"}, &out); code != 1 {
		t.Fatalf("missing file code = %d", code)
	}
	if code, _ := opsMain([]string{"log", "--grep", "("}, &out); code != 2 {
		t.Fatalf("bad regexp code = %d", code)
	}
}

func TestNewLoggerWritesFile(t *testing.T) {
	rf, err := logx.OpenRotating(filepath.Join(t.TempDir(), "logs", botLogName), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	log, err := newLogger("info", "main", rf)
	if err != nil {
		t.Fatal(err)
	}
	log.Info("tick", "inv", 3)
	logFlush()
	lines, err := logx.Tail(filepath.Join(filepath.Dir(rf.Name()), botLogName), 5, nil)
	if err != nil || len(lines) != 1 || !strings.Contains(lines[0], `"inv":3`) {
		t.Fatalf("lines=%v err=%v", lines, err)
	}
}

// A message holding the login link comes out redacted in both sinks (stdout and the log file).
func TestNewLoggerRedactsLoginLink(t *testing.T) {
	dir := t.TempDir()
	rf, err := logx.OpenRotating(filepath.Join(dir, botLogName), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	log, err := newLogger("info", "main", rf)
	os.Stdout = old
	if err != nil {
		t.Fatal(err)
	}
	log.Info("watch: token created; open http://127.0.0.1:8891/watch?t=SECRETTOKEN&x=1")
	logFlush()
	w.Close()
	var so bytes.Buffer
	so.ReadFrom(r)
	fb, _ := os.ReadFile(filepath.Join(dir, botLogName))
	for name, got := range map[string]string{"stdout": so.String(), "file": string(fb)} {
		if strings.Contains(got, "SECRETTOKEN") || !strings.Contains(got, "watch?t=<token>") {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestHideTokenLink(t *testing.T) {
	if hideTokenLink(&bytes.Buffer{}) {
		t.Error("a buffer is not a log file")
	}
	f, err := os.Create(filepath.Join(t.TempDir(), "out.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if !hideTokenLink(f) {
		t.Error("a regular file must not receive the link")
	}
}

func TestSupportLogIncludesRotatedFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "d2bot.log")
	os.WriteFile(p+".2", []byte("old two\n"), 0o600)
	os.WriteFile(p+".1", []byte("old one\n"), 0o600)
	os.WriteFile(p, []byte("live\n"), 0o600)
	if got := string(readWithRotations(p, 1<<20)); got != "old two\nold one\nlive\n" {
		t.Fatalf("%q", got)
	}
	if got := string(readWithRotations(p, 14)); got != "old one\nlive\n" {
		t.Fatalf("budget: %q", got)
	}
}
