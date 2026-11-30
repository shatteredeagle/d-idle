package main

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

type sample struct {
	rss uint64
	pid int
	ok  bool
}

// watchRig drives Watch with a fake clock: each step sends one tick and waits until that sample was taken and handled.
type watchRig struct {
	tick    chan time.Time
	handled chan struct{}
	kills   []int
	cancel  context.CancelFunc
	done    chan struct{}
}

func startWatch(t *testing.T, limit uint64, strikes int, seq []sample) *watchRig {
	t.Helper()
	r := &watchRig{tick: make(chan time.Time), handled: make(chan struct{}), done: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	i := 0
	o := WatchOpts{
		Limit: limit, Strikes: strikes, Interval: time.Second,
		After: func(time.Duration) <-chan time.Time {
			// the previous sample is fully handled once Watch asks for the next tick
			if i > 0 {
				r.handled <- struct{}{}
			}
			return r.tick
		},
		Sample: func() (uint64, int, bool) { s := seq[i]; i++; return s.rss, s.pid, s.ok },
		Kill:   func(pid int) error { r.kills = append(r.kills, pid); return nil },
	}
	go func() { Watch(ctx, o); close(r.done) }()
	return r
}

func (r *watchRig) step() {
	r.tick <- time.Now()
	<-r.handled
}

func (r *watchRig) stop(t *testing.T) {
	r.cancel()
	select {
	case <-r.done:
	case <-time.After(5 * time.Second):
		t.Fatal("Watch did not return after cancel")
	}
}

const gib = 1 << 30

func TestWatchKillsAfterStrikes(t *testing.T) {
	r := startWatch(t, 3*gib, 3, []sample{
		{4 * gib, 10, true}, {4 * gib, 10, true}, {5 * gib, 10, true}, // third strike: kill
		{4 * gib, 10, true}, {1 * gib, 10, true}, // count restarted after the kill, then back under
	})
	r.step()
	r.step()
	if len(r.kills) != 0 {
		t.Fatalf("killed after two samples: %v", r.kills)
	}
	r.step()
	if len(r.kills) != 1 || r.kills[0] != 10 {
		t.Fatalf("kills %v, want [10]", r.kills)
	}
	r.step()
	r.step()
	r.stop(t)
	if len(r.kills) != 1 {
		t.Fatalf("a restarted engine got no grace: %v", r.kills)
	}
}

func TestWatchSpikeAndPidChangeAndGap(t *testing.T) {
	r := startWatch(t, 3*gib, 3, []sample{
		{4 * gib, 10, true}, {4 * gib, 10, true}, {1 * gib, 10, true}, // spike, then fine: reset
		{4 * gib, 10, true}, {4 * gib, 11, true}, // a new engine pid: count restarts at 1
		{4 * gib, 11, true}, {0, 0, false}, // engine gone: reset
		{4 * gib, 12, true}, {4 * gib, 12, true},
	})
	for i := 0; i < 9; i++ {
		r.step()
	}
	r.stop(t)
	if len(r.kills) != 0 {
		t.Fatalf("killed on a spike or a pid change: %v", r.kills)
	}
}

func TestWatchOffWithoutLimit(t *testing.T) {
	done := make(chan struct{})
	go func() {
		Watch(context.Background(), WatchOpts{Sample: func() (uint64, int, bool) { return 0, 0, false }})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Watch with Limit 0 must return at once")
	}
}

func TestParseStat(t *testing.T) {
	for _, c := range []struct {
		in   string
		comm string
		ppid int
		ok   bool
	}{
		{"123 (d2d) S 45 1 1 0 -1", "d2d", 45, true},
		{"9 (my (odd) name) R 7 1", "my (odd) name", 7, true},
		{"nonsense", "", 0, false},
		{"5 (x) S", "", 0, false},
	} {
		comm, ppid, ok := parseStat(c.in)
		if comm != c.comm || ppid != c.ppid || ok != c.ok {
			t.Errorf("%q: %q %d %v", c.in, comm, ppid, ok)
		}
	}
}

func procEntry(m fstest.MapFS, pid, ppid, rssPages string, comm string) {
	m[pid+"/stat"] = &fstest.MapFile{Data: []byte(pid + " (" + comm + ") S " + ppid + " 1 1 0")}
	m[pid+"/statm"] = &fstest.MapFile{Data: []byte("100 " + rssPages + " 5 1 0 50 0")}
}

func TestEngineSampler(t *testing.T) {
	m := fstest.MapFS{}
	procEntry(m, "100", "1", "10", "d2bot")             // the bot, root
	procEntry(m, "200", "100", "1000", "d2d")           // the engine, child of the bot
	procEntry(m, "300", "200", "10", "helper")          // not the engine
	procEntry(m, "400", "1", "5000", "d2d")             // another d2d, not ours
	procEntry(m, "500", "300", "2000", "d2d")           // grandchild d2d, bigger: wins
	m["self/stat"] = &fstest.MapFile{Data: []byte("x")} // non numeric entries are skipped
	rss, pid, ok := EngineSampler(m, 100, "d2d", 4096)()
	if !ok || pid != 500 || rss != 2000*4096 {
		t.Fatalf("got %d %d %v", rss, pid, ok)
	}
	if _, _, ok := EngineSampler(m, 777, "d2d", 4096)(); ok {
		t.Error("an engine under another root was found")
	}
}

func TestRunStartsAndEndsWatch(t *testing.T) {
	r := newFake()
	ctx, cancel := context.WithCancel(context.Background())
	got := make(chan Proc, 1)
	ended := make(chan struct{})
	o := RunOpts{Watch: func(c context.Context, bot Proc) {
		got <- bot
		<-c.Done()
		close(ended)
	}}
	done := make(chan error, 1)
	go func() { done <- Run(ctx, r, testPlan(), o) }()
	select {
	case p := <-got:
		if p != r.proc("d2bot") {
			t.Error("Watch got a proc that is not the bot")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Watch never started")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("Watch context not canceled when Run returned")
	}
	if !strings.HasSuffix(r.events(), "term d2bot,term d2dview") {
		t.Errorf("events %s", r.events())
	}
}
