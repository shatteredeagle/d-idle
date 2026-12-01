package main

import (
	"context"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

// RSS watchdog for d2d. In the container d2d has a cgroup ceiling (`mem_limit: 3g`, S deploy/d2d-container/
// compose.tester.yml) and the kernel kills it past that; on a plain machine nothing does, so a leak would eat the
// user's RAM. The watchdog gives the same outcome: when d2d stays above the limit for Strikes samples in a row it is
// killed (SIGKILL, what the OOM killer sends), and d2bot's own recovery for a dead engine takes over (U: that d2bot
// --managed restarts a killed d2d is the container's behaviour, not yet seen outside it).
const (
	DefaultRSSLimit    = 3 << 30 // the container's ceiling
	DefaultRSSInterval = 30 * time.Second
	DefaultRSSStrikes  = 3 // a short spike (a level load) must not kill the engine
)

// WatchOpts configures Watch. Sample returns the engine's resident set in bytes and its pid; ok false means there is
// no engine to look at right now (starting, restarting).
type WatchOpts struct {
	Limit    uint64
	Interval time.Duration
	Strikes  int
	Sample   func() (rss uint64, pid int, ok bool)
	Kill     func(pid int) error
	After    func(time.Duration) <-chan time.Time // time.After in production, a fake clock in tests
	Logf     func(format string, a ...any)
}

// Watch samples every Interval until ctx ends. A sample at or below Limit, a missing engine or a new pid resets the
// count. After a kill the count starts again, so a restarted engine gets Strikes samples of grace.
func Watch(ctx context.Context, o WatchOpts) {
	if o.Limit == 0 || o.Sample == nil {
		return
	}
	if o.Interval <= 0 {
		o.Interval = DefaultRSSInterval
	}
	if o.Strikes <= 0 {
		o.Strikes = DefaultRSSStrikes
	}
	if o.After == nil {
		o.After = time.After
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	strikes, last := 0, 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-o.After(o.Interval):
		}
		rss, pid, ok := o.Sample()
		if !ok || rss <= o.Limit || pid != last {
			strikes = 0
		}
		last = pid
		if !ok || rss <= o.Limit {
			continue
		}
		strikes++
		o.Logf("d2d uses %d MiB (limit %d MiB), %d of %d samples", rss>>20, o.Limit>>20, strikes, o.Strikes)
		if strikes < o.Strikes {
			continue
		}
		o.Logf("d2d stays above the memory limit; stopping it so the bot can restart it")
		if o.Kill != nil {
			if err := o.Kill(pid); err != nil {
				o.Logf("could not stop d2d: %v", err)
			}
		}
		strikes = 0
	}
}

// Pidder is implemented by a Proc that knows its pid (execProc does).
type Pidder interface{ Pid() int }

// EngineSampler finds the engine as the process named engine (comm, 15 characters at most) that descends from rootPid
// and reports its resident set. proc is the root of a procfs (os.DirFS("/proc") on Linux). When several match, the
// biggest wins. pageSize converts statm pages to bytes.
func EngineSampler(proc fs.FS, rootPid int, engine string, pageSize int) func() (uint64, int, bool) {
	return func() (uint64, int, bool) {
		ents, err := fs.ReadDir(proc, ".")
		if err != nil {
			return 0, 0, false
		}
		type info struct {
			ppid int
			comm string
		}
		all := map[int]info{}
		for _, e := range ents {
			pid, err := strconv.Atoi(e.Name())
			if err != nil {
				continue
			}
			b, err := fs.ReadFile(proc, path.Join(e.Name(), "stat"))
			if err != nil {
				continue
			}
			if comm, ppid, ok := parseStat(string(b)); ok {
				all[pid] = info{ppid, comm}
			}
		}
		descends := func(pid int) bool {
			for i := 0; i < 64 && pid > 1; i++ {
				pid = all[pid].ppid
				if pid == rootPid {
					return true
				}
			}
			return false
		}
		var best uint64
		bestPid := 0
		for pid, in := range all {
			if in.comm != engine || !descends(pid) {
				continue
			}
			b, err := fs.ReadFile(proc, path.Join(strconv.Itoa(pid), "statm"))
			if err != nil {
				continue
			}
			f := strings.Fields(string(b))
			if len(f) < 2 {
				continue
			}
			pages, err := strconv.ParseUint(f[1], 10, 64)
			if err != nil {
				continue
			}
			if rss := pages * uint64(pageSize); bestPid == 0 || rss > best {
				best, bestPid = rss, pid
			}
		}
		return best, bestPid, bestPid != 0
	}
}

// parseStat reads comm and ppid from /proc/<pid>/stat: "pid (comm) S ppid ...", comm may contain spaces and
// parentheses, so the split is at the LAST ')'.
func parseStat(s string) (comm string, ppid int, ok bool) {
	l, r := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if l < 0 || r < l {
		return "", 0, false
	}
	f := strings.Fields(s[r+1:])
	if len(f) < 2 {
		return "", 0, false
	}
	p, err := strconv.Atoi(f[1])
	if err != nil {
		return "", 0, false
	}
	return s[l+1 : r], p, true
}

// ProcWatch builds the production watchdog for a bot process: on Linux it reads /proc, elsewhere there is nothing to
// sample and Watch returns at once (macOS gets its own sampler with its slice; Windows uses SnapshotSampler). limit 0 turns it off.
func ProcWatch(limit uint64, logf func(string, ...any)) func(ctx context.Context, bot Proc) {
	return func(ctx context.Context, bot Proc) {
		pp, ok := bot.(Pidder)
		if !ok || limit == 0 {
			return
		}
		sample := platformSampler(pp.Pid())
		if sample == nil {
			return
		}
		Watch(ctx, WatchOpts{
			Limit: limit, Logf: logf,
			Sample: sample,
			Kill: func(pid int) error {
				p, err := os.FindProcess(pid)
				if err != nil {
					return err
				}
				return p.Kill()
			},
		})
	}
}

// ProcInfo is one row of a process snapshot (Windows: Toolhelp32 plus GetProcessMemoryInfo; tests: a literal).
type ProcInfo struct {
	Pid, Ppid int
	Name      string // image name, ".exe" optional
	RSS       uint64 // working set in bytes
}

// SnapshotSampler is EngineSampler for platforms without procfs: the engine is the process named engine (case and
// ".exe" ignored) that descends from rootPid; the biggest wins. The policy (limit, strikes) stays in Watch.
func SnapshotSampler(snap func() ([]ProcInfo, error), rootPid int, engine string) func() (uint64, int, bool) {
	return func() (uint64, int, bool) {
		list, err := snap()
		if err != nil {
			return 0, 0, false
		}
		ppid := make(map[int]int, len(list))
		for _, p := range list {
			ppid[p.Pid] = p.Ppid
		}
		descends := func(pid int) bool {
			for i := 0; i < 64 && pid > 0; i++ {
				pid = ppid[pid]
				if pid == rootPid {
					return true
				}
			}
			return false
		}
		var best uint64
		bestPid := 0
		for _, p := range list {
			name := strings.TrimSuffix(strings.ToLower(p.Name), ".exe")
			if name != engine || !descends(p.Pid) {
				continue
			}
			if bestPid == 0 || p.RSS > best {
				best, bestPid = p.RSS, p.Pid
			}
		}
		return best, bestPid, bestPid != 0
	}
}
