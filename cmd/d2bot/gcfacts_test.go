package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"

	"log/slog"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
)

func testLog() (*slog.Logger, *bytes.Buffer) {
	var b bytes.Buffer
	return slog.New(slog.NewTextHandler(&b, nil)), &b
}

// A row knob (the runner writes a scenario row and D2SCEN_KNOBS into tuning.json) reaches the applied GC percent when
// startGCPercent runs after the tuner, which both runLive and runD2D now do; the default is 200 (card gcdefault).
func TestStartGCPercentRowKnob(t *testing.T) {
	orig := debug.SetGCPercent(100)
	defer debug.SetGCPercent(orig)

	for _, tc := range []struct {
		name, file string
		want       int
	}{
		{"default", "", 200},
		{"row", `{"version":1,"data":{"overrides":{"bot.gcPercent":250}}}`, 250},
	} {
		t.Run(tc.name, func(t *testing.T) {
			debug.SetGCPercent(100)
			path := filepath.Join(t.TempDir(), "tuning.json")
			if tc.file != "" {
				if err := os.WriteFile(path, []byte(tc.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			tune := env.DefaultTuning() // runLive builds the defaults first (cfg.BuildTuningWith)
			tuner, err := bot.NewTuner(&tune, bot.Config{}, path)
			if err != nil {
				t.Fatal(err)
			}
			log, buf := testLog()
			startGCPercent(log, &tune, tuner)
			if got := debug.SetGCPercent(tc.want); got != tc.want {
				t.Fatalf("GC percent in force %d, want %d", got, tc.want)
			}
			if n := strings.Count(buf.String(), "gc percent"); n != 1 {
				t.Fatalf("%d gc percent lines, want 1: %s", n, buf)
			}
			if !strings.Contains(buf.String(), "percent="+strconv.Itoa(tc.want)) || !strings.Contains(buf.String(), "source=") {
				t.Fatalf("line lacks percent or source: %s", buf)
			}
			if gcPercentNow.Load() != int64(tc.want) {
				t.Fatalf("gcPercentNow %d", gcPercentNow.Load())
			}
		})
	}
}

// The minute line: baseline first, nothing before a minute, then one line with the deltas and the GC percent.
func TestGCFactsMinuteLine(t *testing.T) {
	log, buf := testLog()
	f := newGCFacts(log)
	calls := 0
	f.read = func(m *runtime.MemStats) {
		calls++
		*m = runtime.MemStats{NumGC: uint32(10 * calls), TotalAlloc: uint64(calls) << 30, BuckHashSys: 3 << 20, HeapAlloc: 5 << 20}
	}
	f.pct = func() int { return 300 }
	t0 := time.Unix(1000, 0)
	f.sample(t0)
	f.sample(t0.Add(59 * time.Second))
	if buf.Len() != 0 {
		t.Fatalf("line before a minute: %s", buf)
	}
	f.sample(t0.Add(time.Minute))
	out := buf.String()
	for _, w := range []string{"gcfacts", "gcCycles=10", "allocMB=1024", "buckHashSysKB=3072", "gcPercent=300"} {
		if !strings.Contains(out, w) {
			t.Fatalf("minute line lacks %q: %s", w, out)
		}
	}
	f.sample(t0.Add(90 * time.Second))
	if strings.Count(buf.String(), "gcfacts") != 1 {
		t.Fatalf("second line within the minute: %s", buf)
	}
}

// The heap guard's own loop carries the line, also with the limit off (the d2d path).
func TestHeapGuardCarriesFacts(t *testing.T) {
	log, buf := testLog()
	g := newHeapGuard(log, func() int { return 0 }, t.TempDir())
	g.facts = newGCFacts(log)
	now := time.Unix(0, 0)
	g.now = func() time.Time { return now }
	g.check()
	now = now.Add(time.Minute)
	g.check()
	if !strings.Contains(buf.String(), "gcfacts") {
		t.Fatalf("no minute line: %s", buf)
	}
}
