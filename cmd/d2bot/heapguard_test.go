package main

import (
	"bytes"
	"d2lod-bot/internal/env"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestHeapGuardFiresAndKeepsThreeProfiles(t *testing.T) {
	t.Setenv("GOMEMLIMIT", "1GiB") // the real soft limit stays out of the test process
	var buf bytes.Buffer
	dir := t.TempDir()
	var code int
	used := uint64(100 << 20)
	clock := time.Date(2026, 10, 30, 4, 0, 0, 0, time.UTC)
	g := newHeapGuard(slog.New(slog.NewTextHandler(&buf, nil)), func() int { return 512 }, dir)
	g.heap = func() uint64 { return used }
	g.exit = func(c int) { code = c }
	g.soft = func(int64) {}
	g.now = func() time.Time { clock = clock.Add(time.Second); return clock }
	if g.check() || code != 0 {
		t.Fatal("fired below the limit")
	}
	used = 600 << 20
	for i := 0; i < 5; i++ {
		if !g.check() || code != exitHeap {
			t.Fatalf("round %d: fired=%v code=%d", i, false, code)
		}
	}
	if code != 4 {
		t.Fatalf("exit code %d must be one the supervisor restarts", code)
	}
	if !strings.Contains(buf.String(), "watchdog: heap 600 MB > limit: writing heap profile and exiting for a restart") {
		t.Fatalf("log: %s", buf.String())
	}
	for _, pat := range []string{"heap-*.pprof", "goroutines-*.txt"} {
		m, _ := filepath.Glob(filepath.Join(dir, pat))
		if len(m) != heapGuardKeep {
			t.Fatalf("%s: %d files, want %d", pat, len(m), heapGuardKeep)
		}
	}
}

func TestHeapGuardOffAndSoftLimit(t *testing.T) {
	t.Setenv("GOMEMLIMIT", "1GiB")
	os.Unsetenv("GOMEMLIMIT") // restored by t.Setenv at the end
	limit := 0
	var soft int64
	g := newHeapGuard(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), func() int { return limit }, t.TempDir())
	g.heap = func() uint64 { return 1 << 40 }
	g.exit = func(int) { t.Fatal("exit with the knob at 0") }
	g.soft = func(b int64) { soft = b }
	if g.check() || soft != 0 {
		t.Fatal("knob 0 must be off")
	}
	limit = 1000
	g.exit = func(int) {}
	g.check()
	if want := int64(1250) << 20; soft != want {
		t.Fatalf("soft limit %d, want %d", soft, want)
	}
}

func TestApplyGCPercent(t *testing.T) {
	orig := debug.SetGCPercent(100)
	defer debug.SetGCPercent(orig)
	if prev, ok := applyGCPercent(100); !ok || prev != 100 {
		t.Fatalf("default 100: prev %d ok %v, want 100 true", prev, ok)
	}
	if prev, ok := applyGCPercent(300); !ok || prev != 100 {
		t.Fatalf("300: prev %d ok %v", prev, ok)
	}
	if got := debug.SetGCPercent(300); got != 300 {
		t.Fatalf("GC percent after apply = %d, want 300", got)
	}
	if _, ok := applyGCPercent(0); ok {
		t.Fatal("0 must be ignored")
	}
	if got := debug.SetGCPercent(300); got != 300 {
		t.Fatalf("0 changed the GC percent to %d", got)
	}
}

// The knob defaults to 200 (card gcdefault; Go's own is 100) and the heap guard still sets the soft limit with a higher percent applied.
func TestGCPercentKnobDefaultAndLimit(t *testing.T) {
	if d := env.DefaultBotTuning(); d.GCPercent != 200 {
		t.Fatalf("bot.gcPercent default %d, want 200", d.GCPercent)
	}
	orig := debug.SetGCPercent(100)
	defer debug.SetGCPercent(orig)
	applyGCPercent(400)
	var got int64
	g := newHeapGuard(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), func() int { return 512 }, t.TempDir())
	g.heap = func() uint64 { return 1 << 20 }
	g.soft = func(b int64) { got = b }
	if v, set := os.LookupEnv("GOMEMLIMIT"); set {
		os.Unsetenv("GOMEMLIMIT")
		defer os.Setenv("GOMEMLIMIT", v)
	}
	g.check()
	if want := int64(512) * softLimitPct / 100 << 20; got != want {
		t.Fatalf("soft limit %d, want %d", got, want)
	}
}

// At the chosen rate a runaway-sized allocation still shows up in the heap profile.
func TestMemProfileRateKeepsSamples(t *testing.T) {
	old := runtime.MemProfileRate
	t.Cleanup(func() { runtime.MemProfileRate = old })
	t.Setenv("GODEBUG", "")
	setMemProfileRate()
	if runtime.MemProfileRate != memProfileRate || memProfileRate == 0 {
		t.Fatalf("rate %d, want %d (non-zero)", runtime.MemProfileRate, memProfileRate)
	}
	keep := make([][]byte, 0, 8)
	for i := 0; i < 8; i++ { // 64 MiB objects are sampled with p=0.98 at 16 MiB
		keep = append(keep, make([]byte, 64<<20))
	}
	runtime.GC()
	runtime.GC() // samples publish after a GC cycle
	recs := make([]runtime.MemProfileRecord, 4096)
	n, ok := runtime.MemProfile(recs, true)
	if !ok {
		t.Fatalf("profile of %d records did not fit", n)
	}
	var inuse int64
	for _, r := range recs[:n] {
		inuse += r.InUseBytes()
	}
	if inuse < 128<<20 {
		t.Fatalf("heap profile in use %d MB for a 512 MB allocation: unusable at rate %d", inuse>>20, memProfileRate)
	}
	runtime.KeepAlive(keep)
}
