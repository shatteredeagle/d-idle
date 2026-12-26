package bot

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Card stallwatch (docs/probes/nest-fight-2026-12-05.md): one line when the bot process itself was starved (App Nap, CPU
// pressure: a ticker that fires far later than it was asked to), so a report separates a starved process from a logic
// loop without ssh to the owner's machine. The watch runs on its own goroutine and reads the wall clock only.
const (
	schedTick = 250 * time.Millisecond // how often the watch looks
	schedGap  = 500 * time.Millisecond // a tick later than schedTick plus this logs "sched: late tick"
)

// Card stalldump2 (SXPR6394: a 28035 s stall whose only dumps were taken after it ended) and stallhot (a hot loop of fast
// control-socket calls always shows conn.Read on top, so one dump of top frames cannot tell it from a blocked call): when
// the runner loop has not started an iteration for stallDumpAfter of wall time, the watch writes up to stallEpisodeDumps
// goroutine dumps, stallDumpEvery of wall time apart, each with the full runner stack, and says hotLoop=true when the
// progress counter moved between two dumps of the episode. At most stallDumpMax dumps per run. Observational only.
const (
	stallDumpAfter    = 60 * time.Second
	stallDumpEvery    = 10 * time.Second
	stallEpisodeDumps = 3
	stallDumpMax      = 9
)

// stallDump decides when to dump; it is pure (wall time in, a sink out) so the test needs no sleeps.
type stallDump struct {
	log      *slog.Logger
	sink     func(stalled time.Duration, hot bool) (path, stack string) // writes the dump, returns where ("" when it could not) and the runner stack
	info     func() (state, step string)
	progress func() int64 // moves whenever the runner makes a control-socket round trip (nil: hotLoop is never set)
	k        int          // dumps written in the current episode
	n        int          // dumps written this run
	seen     int64
	lastAt   time.Time // wall time of the previous dump of this episode
	lastProg int64
}

// Check takes the wall time of the last runner iteration start (unix nanos, 0: none yet) and the current wall time.
func (d *stallDump) Check(lastTick int64, now time.Time) {
	if lastTick == 0 {
		return
	}
	if lastTick != d.seen {
		d.seen, d.k = lastTick, 0
	}
	stalled := now.Sub(time.Unix(0, lastTick))
	if d.k >= stallEpisodeDumps || d.n >= stallDumpMax || stalled < stallDumpAfter {
		return
	}
	if d.k > 0 && now.Sub(d.lastAt) < stallDumpEvery {
		return
	}
	var prog int64
	if d.progress != nil {
		prog = d.progress()
	}
	hot := d.k > 0 && prog != d.lastProg
	d.k++
	d.n++
	d.lastAt, d.lastProg = now, prog
	path, stack := d.sink(stalled, hot)
	var state, step string
	if d.info != nil {
		state, step = d.info()
	}
	d.log.Warn("stall dump", "file", path, "n", d.k, "stalledSec", int(stalled.Seconds()), "hotLoop", hot, "state", state, "step", step, "runnerFrames", stack)
}

// dumpGoroutines writes the full goroutine profile (debug=2) to dir/stall-<unix>.txt, after a header line that carries
// hotLoop, and returns the path. stack is every frame of the goroutine that sits in Runner.Run: the d2dctl verb in
// flight lives in a package this card does not own, so the frames name the verb call when the runner is in one.
func dumpGoroutines(dir string, now time.Time, hot bool) (path, stack string) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# stall dump hotLoop=%t\n", hot)
	_ = pprof.Lookup("goroutine").WriteTo(&b, 2)
	stack = runnerFrames(b.String(), 0)
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		return "", stack
	}
	p := filepath.Join(dir, "stall-"+strconv.FormatInt(now.Unix(), 10)+".txt")
	if os.WriteFile(p, b.Bytes(), 0o644) != nil {
		return "", stack
	}
	return p, stack
}

// runnerFrames returns the first n function lines (0: all) of the goroutine whose stack contains Runner.Run, joined by " < ".
func runnerFrames(dump string, n int) string {
	for _, g := range strings.Split(dump, "\n\n") {
		if !strings.Contains(g, "bot.(*Runner).Run(") {
			continue
		}
		var fr []string
		for _, l := range strings.Split(g, "\n")[1:] {
			if l != "" && l[0] != '\t' && (n <= 0 || len(fr) < n) {
				if i := strings.LastIndex(l, "("); i > 0 {
					l = l[:i]
				}
				fr = append(fr, strings.TrimPrefix(l, "d2lod-bot/internal/"))
			}
		}
		return strings.Join(fr, " < ")
	}
	return ""
}

// stallDumper wires the dump to the runner: the dump goes next to the death log (the run's data dir).
func (r *Runner) stallDumper() *stallDump {
	return &stallDump{
		log: r.e.Log,
		sink: func(_ time.Duration, hot bool) (string, string) {
			dir := ""
			if r.cfg.DeathLogPath != "" {
				dir = filepath.Dir(r.cfg.DeathLogPath)
			}
			return dumpGoroutines(dir, time.Now(), hot)
		},
		progress: r.stepProgress,
		info: func() (string, string) {
			r.mu.Lock()
			defer r.mu.Unlock()
			return string(r.st), fmt.Sprint(r.activity)
		},
	}
}

// stepProgress is the wall time (unix nanos) of the last successful lockstep step: it moves with every step, so a hot
// loop of fast calls advances it while a call blocked in Read does not. 0 on a wall clock (no lockstep, no signal).
func (r *Runner) stepProgress() int64 {
	if c, ok := r.e.Clock.(interface{ LastStep() time.Time }); ok {
		if t := c.LastStep(); !t.IsZero() {
			return t.UnixNano()
		}
	}
	return 0
}

// nestProbe is what the Fighter offers for the nested-fight invariant (combat.Fighter implements it).
type nestProbe interface {
	FightDepth() int
	NestRefusals() int64
}

// schedWatch is the pure part: feed it the time of each tick.
type schedWatch struct {
	log      *slog.Logger
	last     time.Time
	probe    nestProbe
	refused  int64
	episode  bool // an invariant line was written and the fight has not ended since
	nestSeen int  // nested-fight lines written (tests)
}

// Observe takes the time of one tick and logs a late tick and, once per episode, a refused nested fight.
func (w *schedWatch) Observe(now time.Time) {
	if !w.last.IsZero() {
		if gap := now.Sub(w.last); gap > schedTick+schedGap {
			w.log.Warn("sched: late tick", "gap", gap.Round(time.Millisecond), "expected", schedTick)
		}
	}
	w.last = now
	if w.probe == nil {
		return
	}
	if w.probe.FightDepth() == 0 {
		w.episode = false
	}
	if n := w.probe.NestRefusals(); n > w.refused {
		w.refused = n
		if !w.episode {
			w.episode = true
			w.nestSeen++
			w.log.Warn("invariant: a nested fight was refused", "depth", w.probe.FightDepth(), "refused", n)
		}
	}
}

// watchSched runs the watch until ctx ends.
// tick holds the wall unix nanos at which the runner loop began its latest iteration.
func (r *Runner) watchSched(ctx context.Context, tick *atomic.Int64) {
	w := &schedWatch{log: r.e.Log}
	if p, ok := r.d.Fighter.(nestProbe); ok {
		w.probe = p
	}
	sd := r.stallDumper()
	t := time.NewTicker(schedTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			w.Observe(now)
			sd.Check(tick.Load(), now)
		}
	}
}
