package main

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

const stopLog = `{"msg":"split","id":"den","saved":true,"min":10}
{"msg":"pace","vmin":12}
{"msg":"split","id":"blood-raven","saved":true,"min":40}
`

func TestStopResultSignal(t *testing.T) {
	tr := filepath.Join(t.TempDir(), "x.bot.log")
	if err := os.WriteFile(tr, []byte(stopLog), 0o644); err != nil {
		t.Fatal(err)
	}
	sig, cancel := context.WithCancel(context.Background())
	cancel()
	res := stopResult(sig, sig, tr, 0, scenario.Result{})
	if res.Status != scenario.Blocked || res.State == nil || res.State.WritesAfterStart != 0 {
		t.Fatalf("%+v", res)
	}
	for _, w := range []string{"stopped by request", "writes after start: 0", "blood-raven", "den"} {
		if !strings.Contains(res.Reason, w) {
			t.Errorf("reason %q lacks %q", res.Reason, w)
		}
	}
}

func TestStopResultWallCapNoSplit(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), timeZero())
	defer cancel()
	res := stopResult(ctx, context.Background(), filepath.Join(t.TempDir(), "none"), -1, scenario.Result{})
	if !strings.Contains(res.Reason, "wall cap") || !strings.Contains(res.Reason, "writes after start: unknown") || !strings.Contains(res.Reason, "no split reached") {
		t.Errorf("reason %q", res.Reason)
	}
}

// A real SIGTERM to a subprocess running the same signal context as exec-one must end in a result file.
func TestStopSignalSubprocess(t *testing.T) {
	if out := os.Getenv("D2SCEN_STOP_HELPER"); out != "" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer stop()
		_ = os.WriteFile(out+".ready", nil, 0o644)
		<-ctx.Done()
		res := stopResult(ctx, ctx, out+".bot.log", 0, scenario.Result{})
		f, _ := os.Create(out)
		_ = scenario.WriteJSON(f, []scenario.Result{res})
		f.Close()
		return
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "results.json")
	if err := os.WriteFile(out+".bot.log", []byte(stopLog), 0o644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestStopSignalSubprocess$")
	c.Env = append(os.Environ(), "D2SCEN_STOP_HELPER="+out)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	for { // the helper signals readiness by a file; no wall-clock ceiling, the test timeout bounds a hang
		if _, err := os.Stat(out + ".ready"); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("helper exited early: %v", err)
		default:
		}
		runtimeGosched()
	}
	_ = c.Process.Signal(syscall.SIGTERM)
	if err := <-done; err != nil {
		t.Fatalf("helper: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(b), "blood-raven") || !strings.Contains(string(b), `"BLOCKED"`) {
		t.Fatalf("results.json after SIGTERM: %v %s", err, b)
	}
}

func timeZero() time.Time { return time.Unix(1, 0) }
func runtimeGosched()     { runtime.Gosched() }
