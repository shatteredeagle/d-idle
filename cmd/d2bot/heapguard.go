package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/env"
)

// exitHeap is the exit code of the heap guard: the supervisor restarts it like any panic storm (supervise.go).
const exitHeap = exitStorm

const (
	heapGuardEvery = 2 * time.Second // a runaway allocates about 2 GB/s (V: soak sample 04:42:55, 27.8 GB in under 30 s)
	heapGuardKeep  = 3               // profile sets kept in the state dir
	softLimitPct   = 125             // GC soft memory limit, percent of the guard limit
)

// memProfileRate is the heap profile sampling interval in bytes. The runtime default (512 KiB) makes every distinct
// allocation stack a never-freed profile bucket that mProf_Flush walks once per GC cycle (V: 2.8 s to 20 s per 60 s
// window, docs/probes/fable-review-fbpipe-2026-12-18.md). 16 MiB samples about 30 times less often; the runaway the
// guard exists for allocates GBs, so its profile still carries hundreds of samples. U: the value is reasoned, not
// measured (checklist in task 75059). Never 0: that empties the heap profile (owner's yes needed).
const memProfileRate = 16 << 20

// setMemProfileRate applies memProfileRate unless GODEBUG already sets memprofilerate. It must run before the first
// allocation-heavy goroutine starts, so main.go calls it from init.
func setMemProfileRate() {
	if strings.Contains(os.Getenv("GODEBUG"), "memprofilerate") {
		return
	}
	runtime.MemProfileRate = memProfileRate
}

// heapGuard is the defence in depth against an unbounded allocation anywhere in the bot: past limitMB of heap in use
// it logs, writes a heap profile and a goroutine dump to dir and exits with exitHeap, long before the kernel's OOM
// killer would end the process (which leaves no evidence and takes the tens of GB with it).
type heapGuard struct {
	log     *slog.Logger
	limitMB func() int // knob bot.heapLimitMB, read every check; 0 = off
	dir     string
	every   time.Duration
	heap    func() uint64 // heap in use, bytes
	now     func() time.Time
	sleep   func(ctx context.Context, d time.Duration)
	exit    func(code int)
	soft    func(bytes int64) // debug.SetMemoryLimit
	softMB  int
	facts   *gcFacts // the once-a-minute GC line (card gcfacts); nil in tests
}

func newHeapGuard(log *slog.Logger, limitMB func() int, dir string) *heapGuard {
	return &heapGuard{log: log, limitMB: limitMB, dir: dir, every: heapGuardEvery, now: time.Now, exit: os.Exit,
		heap: func() uint64 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			return m.HeapInuse
		},
		sleep: func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		},
		soft: func(b int64) { debug.SetMemoryLimit(b) },
	}
}

// check reports whether the guard fired.
func (g *heapGuard) check() bool {
	if g.facts != nil {
		g.facts.sample(g.now())
	}
	limit := g.limitMB()
	if limit <= 0 {
		return false
	}
	if _, set := os.LookupEnv("GOMEMLIMIT"); !set && g.softMB != limit && g.soft != nil {
		g.softMB = limit
		g.soft(int64(limit) * softLimitPct / 100 << 20)
	}
	used := g.heap()
	if used>>20 <= uint64(limit) {
		return false
	}
	g.log.Error("watchdog: heap "+fmt.Sprint(used>>20)+" MB > limit: writing heap profile and exiting for a restart",
		"heapMB", used>>20, "limitMB", limit, "dir", g.dir)
	if err := g.writeProfiles(); err != nil {
		g.log.Error("watchdog: heap profile not written", "err", err)
	}
	g.exit(exitHeap)
	return true
}

// writeProfiles writes heap-<time>.pprof and goroutines-<time>.txt and keeps the newest heapGuardKeep of each.
func (g *heapGuard) writeProfiles() error {
	if err := os.MkdirAll(g.dir, 0o755); err != nil {
		return err
	}
	stamp := g.now().Format("20060102-150405")
	var first error
	for _, p := range []struct{ prefix, ext, name string }{{"heap", ".pprof", "heap"}, {"goroutines", ".txt", "goroutine"}} {
		path := filepath.Join(g.dir, p.prefix+"-"+stamp+p.ext)
		f, err := os.Create(path)
		if err != nil {
			first = firstErr(first, err)
			continue
		}
		debugLevel := 0
		if p.name == "goroutine" {
			debugLevel = 2
		}
		err = pprof.Lookup(p.name).WriteTo(f, debugLevel)
		first = firstErr(first, err, f.Close())
		prune(g.dir, p.prefix+"-", p.ext, heapGuardKeep)
	}
	return first
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// prune removes all but the newest keep files named prefix*ext (the time stamp sorts by name).
func prune(dir, prefix, ext string, keep int) {
	names, _ := filepath.Glob(filepath.Join(dir, prefix+"*"+ext))
	sort.Strings(names)
	for len(names) > keep {
		_ = os.Remove(names[0])
		names = names[1:]
	}
}

func (g *heapGuard) run(ctx context.Context) {
	for ctx.Err() == nil {
		if g.check() {
			return
		}
		g.sleep(ctx, g.every)
	}
}

// applyGCPercent sets the GC target percent once at start (knob bot.gcPercent, card d2botgogc) and returns the previous
// value. 100 is Go's default, so the knob's default changes nothing; the soft memory limit the heap guard sets stays the
// ceiling for a higher percent. A value of 0 or below is ignored (negative would switch the GC off) and reports false.
func applyGCPercent(pct int) (prev int, applied bool) {
	if pct <= 0 {
		return 0, false
	}
	return debug.SetGCPercent(pct), true
}

const gcFactsEvery = time.Minute

// gcPercentNow is the GC percent in force; the minute line quotes it so a log shows which setting a window ran with.
var gcPercentNow atomic.Int64

// knobValuer is the part of bot.Tuner that names where a knob's live value comes from.
type knobValuer interface {
	Value(key string) (float64, string, error)
}

// startGCPercent applies knob bot.gcPercent once and logs it once: previous, applied, source. Call it after the tuner
// has merged the row, D2SCEN_KNOBS and tuning.json layers (right after applyRunPresets): at the old call site in
// runLive the d2d lab path never reached it, so the knob did nothing there. Source is the tuner's: "default", "profile",
// "overlay", "config" or "dashboard" (the saved tuning.json, which is where the runner puts a row's knobs).
func startGCPercent(log *slog.Logger, tune *env.Tuning, tuner knobValuer) {
	src := "default"
	if tuner != nil {
		if _, s, err := tuner.Value("bot.gcPercent"); err == nil {
			src = s
		}
	}
	prev, applied := applyGCPercent(tune.Bot.GCPercent)
	if !applied {
		prev = debug.SetGCPercent(-1) // read the current value without changing it
		debug.SetGCPercent(prev)
	}
	now := prev
	if applied {
		now = tune.Bot.GCPercent
	}
	gcPercentNow.Store(int64(now))
	_, gogcEnv := os.LookupEnv("GOGC")
	log.Info("gc percent", "prev", prev, "applied", applied, "percent", now, "source", src, "gogcEnv", gogcEnv)
}

// gcFacts logs one line a minute with deltas of the runtime's GC counters (card gcfacts): the bucket table
// (BuckHashSys) is what mProf_Flush walks inside every GC cycle. It piggybacks on the heap guard's loop, no ticker.
type gcFacts struct {
	log  *slog.Logger
	read func(*runtime.MemStats)
	pct  func() int
	last time.Time
	prev runtime.MemStats
	have bool
}

func newGCFacts(log *slog.Logger) *gcFacts {
	return &gcFacts{log: log, read: runtime.ReadMemStats, pct: func() int { return int(gcPercentNow.Load()) }}
}

// sample logs when a minute has passed since the last line; the first call only records the baseline.
func (f *gcFacts) sample(now time.Time) {
	if !f.have {
		f.read(&f.prev)
		f.last, f.have = now, true
		return
	}
	if now.Sub(f.last) < gcFactsEvery {
		return
	}
	var m runtime.MemStats
	f.read(&m)
	f.log.Info("gcfacts", "gcCycles", m.NumGC-f.prev.NumGC, "allocMB", (m.TotalAlloc-f.prev.TotalAlloc)>>20,
		"heapAllocMB", m.HeapAlloc>>20, "buckHashSysKB", m.BuckHashSys>>10,
		"gcPauseMs", (m.PauseTotalNs-f.prev.PauseTotalNs)/1e6, "gcPercent", f.pct(),
		"windowSec", int(now.Sub(f.last).Seconds()))
	f.prev, f.last = m, now
}
