package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func ts(d time.Duration) string { return t0.Add(d).Format(time.RFC3339) }

func yes(int) bool { return true }
func no(int) bool  { return false }

func TestClassify(t *testing.T) {
	run := func(mod func(*stateDoc)) *stateDoc {
		s := &stateDoc{Schema: 2, State: stRunning, PID: 42, Dashboard: "http://127.0.0.1:9", Started: ts(-time.Hour), Updated: ts(-2 * time.Second), Version: "0.2.0"}
		if mod != nil {
			mod(s)
		}
		return s
	}
	for _, c := range []struct {
		name  string
		st    *stateDoc
		le    *lastExit
		alive func(int) bool
		level string
		code  int
		run   bool
	}{
		{"running", run(nil), nil, yes, lvRunning, 0, true},
		{"schema 1 has no heartbeat", &stateDoc{Schema: 1, PID: 42, Started: ts(-time.Hour)}, nil, yes, lvRunning, 0, true},
		{"starting", run(func(s *stateDoc) { s.State = stStarting }), nil, yes, lvStarting, 3, true},
		{"stopping", run(func(s *stateDoc) { s.State = stStopping }), nil, yes, lvStopping, 3, true},
		{"unresponsive", run(func(s *stateDoc) { s.Updated = ts(-HeartbeatStale - time.Second) }), nil, yes, lvUnresponsive, 3, true},
		{"fresh edge", run(func(s *stateDoc) { s.Updated = ts(-HeartbeatStale) }), nil, yes, lvRunning, 0, true},
		{"attention", run(func(s *stateDoc) { s.Attention = 2 }), nil, yes, lvAttention, 0, true},
		{"death", run(func(s *stateDoc) { s.Hero = "death" }), nil, yes, lvAttention, 0, true},
		{"update", run(func(s *stateDoc) { s.Update = "ready" }), nil, yes, lvUpdateReady, 0, true},
		{"stall", run(func(s *stateDoc) { s.Hero = "stall" }), nil, yes, lvGame, 0, true},
		{"dead pid is a crash", run(nil), nil, no, lvCrashed, 5, false},
		{"dead pid with reason", run(nil), &lastExit{Code: 1, PID: 42, Reason: "d2bot exited: boom"}, no, lvCrashed, 5, false},
		{"stopped, never ran", nil, nil, no, lvStopped, 4, false},
		{"stopped, clean exit", nil, &lastExit{Code: 0, Reason: "x"}, no, lvStopped, 4, false},
		{"crashed, last exit failed", nil, &lastExit{Code: 1, Reason: "d2bot exited: boom"}, no, lvCrashed, 5, false},
	} {
		s := classify(t0, c.st, c.le, c.alive)
		if s.Level != c.level || s.Code() != c.code || s.Running != c.run {
			t.Errorf("%s: got %s code %d running %v (%s)", c.name, s.Level, s.Code(), s.Running, s.Summary)
		}
	}
	s := classify(t0, run(nil), &lastExit{Code: 1, PID: 42, Reason: "d2bot exited: boom"}, no)
	if !strings.Contains(s.Reason, "d2bot exited: boom") {
		t.Errorf("reason %q", s.Reason)
	}
	if s := classify(t0, run(nil), &lastExit{Code: 1, PID: 7, Reason: "other run"}, no); strings.Contains(s.Reason, "other run") {
		t.Errorf("a last-exit of another pid explained this crash: %q", s.Reason)
	}
	if s := classify(t0, run(nil), nil, yes); s.UptimeSec != 3600 || s.HeartbeatAgeSec == nil || *s.HeartbeatAgeSec != 2 {
		t.Errorf("uptime %d heartbeat %v", s.UptimeSec, s.HeartbeatAgeSec)
	}
}

func TestStateRoundTripAndSchema1(t *testing.T) {
	f := filepath.Join(t.TempDir(), "state.json")
	// what the schema 1 launcher wrote: a reader of schema 2 must accept it, a schema 1 reader must accept ours.
	old := `{"pid":7,"dashboard":"http://127.0.0.1:5","ports":{"Watch":5,"Answer":6,"Tap":7,"API":8},"started":"2026-12-02T10:00:00Z"}`
	if err := os.WriteFile(f, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := readState(f)
	if err != nil || s.Schema != 1 || s.PID != 7 || s.Ports.API != 8 || s.State != "" {
		t.Fatalf("schema 1: %+v %v", s, err)
	}
	k := newStateKeeper(f, stateDoc{PID: 9, Dashboard: "http://127.0.0.1:5", Ports: Ports{Watch: 5}, Started: ts(0), Version: "0.2.0", Data: "/d", Game: "ok"}, func() time.Time { return t0 })
	k.write()
	b, _ := os.ReadFile(f)
	var generic map[string]any
	if err := json.Unmarshal(b, &generic); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"pid", "dashboard", "ports", "started", "schema", "state", "updated", "version", "data", "game"} {
		if _, ok := generic[key]; !ok {
			t.Errorf("state.json lacks %q: %s", key, b)
		}
	}
	got, err := readState(f)
	if err != nil || got.Schema != 2 || got.State != stStarting || got.Updated != ts(0) || got.Game != "ok" {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	if fi, _ := os.Stat(f); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 { // Windows: the ACL, not mode bits
		t.Errorf("mode %v", fi.Mode())
	}
	// unknown keys from a later schema are ignored
	if err := os.WriteFile(f, []byte(`{"schema":3,"pid":1,"future":{"a":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := readState(f); err != nil || s.Schema != 3 || s.PID != 1 {
		t.Errorf("future schema: %+v %v", s, err)
	}
	k.setState(stStopping)
	k.setState(stRunning) // never goes back
	if got, _ := readState(f); got.State != stStopping {
		t.Errorf("state went back: %+v", got)
	}
	k.close()
	k.write() // a late heartbeat must not bring the file back
	if _, err := os.Stat(f); err == nil {
		t.Error("state.json written after close")
	}
}

func TestLoadStatusUnreadable(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "state.json"), "{not json", 0o600)
	if s := loadStatus(dir, t0, yes, func(string) bool { return true }, "L"); s.Level != lvCrashed || s.Code() != exitCrashed {
		t.Errorf("%+v", s)
	}
	if s := loadStatus(filepath.Join(dir, "nope"), t0, yes, func(string) bool { return true }, "L"); s.Level != lvStopped {
		t.Errorf("missing folder: %+v", s)
	}
}

// ---- over the whole run(): fake runner, real files ----

type fclock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fclock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fclock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

// sub returns a copy of d with its own output buffers (the launcher's goroutines write to d's).
func sub(d deps) (deps, *bytes.Buffer, *bytes.Buffer) {
	var o, e bytes.Buffer
	d.Stdout, d.Stderr = &o, &e
	return d, &o, &e
}

func fast() <-chan time.Time { return time.After(time.Millisecond) }

type launched struct {
	cancel context.CancelFunc
	done   chan int
	data   string
	fr     *fakeRunner
	out    *bytes.Buffer
	errb   *bytes.Buffer
}

func startLauncher(t *testing.T, d deps, fr *fakeRunner, game string) *launched {
	t.Helper()
	d, out, errb := sub(d)
	d.NewRunner = func(string) Runner { return fr }
	if d.Beat == nil {
		d.Beat = fast
	}
	ctx, cancel := context.WithCancel(context.Background())
	l := &launched{cancel: cancel, done: make(chan int, 1), data: filepath.Join(filepath.Dir(d.Exe), "data"), fr: fr, out: out, errb: errb}
	go func() { l.done <- run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "4"}, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
	waitFor(t, func() bool { _, err := readState(filepath.Join(l.data, "state.json")); return err == nil })
	t.Cleanup(cancel)
	return l
}

func (l *launched) state(t *testing.T) stateDoc {
	t.Helper()
	s, err := readState(filepath.Join(l.data, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestStatusStopLifecycleEndToEnd(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	fr := newFake()
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	d.PidAlive = func(int) bool { _, err := os.Stat(filepath.Join(data, "state.json")); return err == nil }
	l := startLauncher(t, d, fr, game)

	st := l.state(t)
	if st.Schema != 2 || st.PID != os.Getpid() || st.Version != bundleVersion || st.Data != data || st.Game != VerdictOK || st.Started == "" {
		t.Fatalf("state %+v", st)
	}
	// no watch.token yet: still starting
	if rc, out, _ := runSub(t, d, "status"); rc != exitStarting || !strings.Contains(out, "starting") {
		t.Errorf("starting: rc %d %q", rc, out)
	}
	// d2bot makes the token: the launcher becomes running, and no output ever carries the token
	secret := "WATCH" + "-" + "TOK" + "-0123456789abcdef"
	writeFile(t, filepath.Join(data, "watch.token"), secret, 0o600)
	waitFor(t, func() bool { return l.state(t).State == stRunning })
	rc, out, errs := runSub(t, d, "status")
	if rc != exitOK || !strings.Contains(out, "didle: running") || !strings.Contains(out, "http://127.0.0.1:") {
		t.Errorf("running: rc %d %q", rc, out)
	}
	rc, js, _ := runSub(t, d, "status", "--json")
	var s Status
	if rc != exitOK || json.Unmarshal([]byte(js), &s) != nil || s.Level != lvRunning || !s.Running || s.PID != os.Getpid() || s.Ports == nil || s.Ports.Watch == 0 {
		t.Errorf("json: rc %d %s", rc, js)
	}
	for _, o := range []string{out, errs, js, string(mustRead(t, filepath.Join(data, "state.json")))} {
		if strings.Contains(o, secret) || strings.Contains(o, "?t=") {
			t.Errorf("the token leaked: %s", o)
		}
	}

	// didle stop: the ordered stop (bot first, alone, then the tap), a last-exit that says why, no state file.
	if rc, out, errs := runSub(t, d, "stop"); rc != exitOK || !strings.Contains(out, "stopped") {
		t.Fatalf("stop: rc %d %q %q", rc, out, errs)
	}
	if rc := <-l.done; rc != exitOK {
		t.Fatalf("launcher rc %d: %s", rc, l.errb)
	}
	if ev := fr.events(); !strings.HasSuffix(ev, "term d2bot,term d2dview") {
		t.Errorf("stop order: %s", ev)
	}
	le, err := readLastExit(filepath.Join(data, "last-exit.json"))
	if err != nil || le.Code != 0 || le.Reason != "stopped by didle stop" || le.Schema != 1 || le.PID != os.Getpid() || le.Logs == "" {
		t.Errorf("last-exit %+v %v", le, err)
	}
	for _, f := range []string{"state.json", stopRequestFile} {
		if _, err := os.Stat(filepath.Join(data, f)); err == nil {
			t.Errorf("%s left behind", f)
		}
	}
	if rc, out, _ := runSub(t, d, "status"); rc != exitStopped || !strings.Contains(out, "not running") {
		t.Errorf("after stop: rc %d %q", rc, out)
	}
	if rc, out, _ := runSub(t, d, "stop"); rc != exitStopped || !strings.Contains(out, "nothing to stop") {
		t.Errorf("second stop: rc %d %q", rc, out)
	}
}

func runSub(t *testing.T, d deps, args ...string) (int, string, string) {
	t.Helper()
	d, o, e := sub(d)
	d.Poll = fast
	rc := run(context.Background(), args, d)
	return rc, o.String(), e.String()
}

func mustRead(t *testing.T, f string) []byte {
	t.Helper()
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCrashLeavesReason(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	fr := newFake()
	l := startLauncher(t, d, fr, game)
	fr.proc("d2bot").end <- context.DeadlineExceeded // the bot dies on its own
	if rc := <-l.done; rc != exitFail {
		t.Fatalf("rc %d", rc)
	}
	le, err := readLastExit(filepath.Join(l.data, "last-exit.json"))
	if err != nil || le.Code != exitFail || !strings.Contains(le.Reason, "d2bot exited") {
		t.Fatalf("last-exit %+v %v", le, err)
	}
	rc, out, _ := runSub(t, d, "status")
	if rc != exitCrashed || !strings.Contains(out, "crashed") || !strings.Contains(out, "d2bot exited") || !strings.Contains(out, "logs:") {
		t.Errorf("rc %d %q", rc, out)
	}
	// the next start clears the old verdict
	l2 := startLauncher(t, d, newFake(), game)
	if _, err := os.Stat(filepath.Join(l.data, "last-exit.json")); err == nil {
		t.Error("last-exit.json of the earlier run survived a new start")
	}
	l2.cancel()
	<-l2.done
	if le, err := readLastExit(filepath.Join(l.data, "last-exit.json")); err != nil || le.Code != 0 || !strings.Contains(le.Reason, "Ctrl+C") {
		t.Errorf("signal stop: %+v %v", le, err)
	}
}

func TestKilledLauncherIsStale(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	doc := stateDoc{Schema: 2, State: stRunning, PID: 99999, Dashboard: "http://127.0.0.1:1", Started: ts(-time.Hour), Updated: ts(-time.Minute)}
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, doc)), 0o600)
	d.PidAlive = no
	rc, out, _ := runSub(t, d, "status")
	if rc != exitCrashed || !strings.Contains(out, "died without a clean exit") {
		t.Errorf("rc %d %q", rc, out)
	}
	if rc, out, _ := runSub(t, d, "stop"); rc != exitStopped || !strings.Contains(out, "nothing to stop") {
		t.Errorf("stop of a stale file: rc %d %q", rc, out)
	}
	if _, err := os.Stat(filepath.Join(data, stopRequestFile)); err == nil {
		t.Error("a stop request was written for a dead launcher")
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestStopOlderLauncherAndTimeout(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	d.PidAlive = yes
	writeFile(t, filepath.Join(data, "state.json"), `{"pid":5,"dashboard":"x","started":"`+ts(-time.Hour)+`"}`, 0o600)
	rc, _, errs := runSub(t, d, "stop")
	if rc != exitFail || !strings.Contains(errs, "Ctrl+C") {
		t.Errorf("schema 1: rc %d %q", rc, errs)
	}
	if _, err := os.Stat(filepath.Join(data, stopRequestFile)); err == nil {
		t.Error("a request was written for a launcher that cannot read it")
	}
	// a launcher that never answers: the request is withdrawn and the failure is reported
	ck := &fclock{t: t0}
	d.Now = ck.Now
	d.Poll = func() <-chan time.Time { ck.Add(10 * time.Second); return time.After(0) }
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, stateDoc{Schema: 2, State: stRunning, PID: 5, Started: ts(-time.Hour), Updated: t0.Format(time.RFC3339)})), 0o600)
	d2, _, e2 := sub(d)
	if rc := run(context.Background(), []string{"--grace", "20s", "stop"}, d2); rc != exitFail || !strings.Contains(e2.String(), "did not stop in time") {
		t.Errorf("timeout: rc %d %q", rc, e2)
	}
	if _, err := os.Stat(filepath.Join(data, stopRequestFile)); err == nil {
		t.Error("the stale request was left for the next launcher")
	}
}

func TestSubcommandUsage(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	for _, args := range [][]string{{"frobnicate"}, {"status", "extra"}, {"stop", "--json"}, {"status", "--bogus"}} {
		if rc, _, _ := runSub(t, d, args...); rc != exitSetup {
			t.Errorf("%v: rc %d", args, rc)
		}
	}
	// status never creates the data folder
	if rc, _, _ := runSub(t, d, "status"); rc != exitStopped {
		t.Errorf("rc %d", rc)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(d.Exe), "data")); err == nil {
		t.Error("status created the data folder")
	}
}

func TestHeartbeatAdvances(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	ck := &fclock{t: t0}
	d.Now = ck.Now
	// heartbeat reads its start time before its first wait on Beat; advancing the clock earlier makes that
	// start time already 6 s late and no write is ever due. So advance only after Beat has been asked once.
	var beats atomic.Int32
	d.Beat = func() <-chan time.Time { beats.Add(1); return fast() }
	l := startLauncher(t, d, newFake(), game)
	waitFor(t, func() bool { return beats.Load() > 0 })
	first := l.state(t).Updated
	ck.Add(6 * time.Second)
	waitFor(t, func() bool { return l.state(t).Updated != first })
	l.cancel()
	<-l.done
}

func TestConcurrentStarts(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	l := startLauncher(t, d, newFake(), game)
	first := l.state(t)
	// a second launcher on the same data folder is refused and leaves the first one's files alone
	d2, _, e2 := sub(d)
	d2.NewRunner = func(string) Runner { return newFake() }
	if rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "4"}, d2); rc != exitSetup || !strings.Contains(e2.String(), "already running") {
		t.Errorf("second start: rc %d %q", rc, e2)
	}
	if got := l.state(t); got.PID != first.PID || got.Started != first.Started {
		t.Errorf("second start touched state.json: %+v", got)
	}
	l.cancel()
	<-l.done

	// the lock itself: of many racers exactly one wins
	f := filepath.Join(t.TempDir(), "didle.lock")
	var won atomic.Int32
	var wg sync.WaitGroup
	var rels sync.Map
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if rel, err := AcquireLock(f); err == nil {
				won.Add(1)
				rels.Store(i, rel)
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Errorf("%d racers got the lock", won.Load())
	}
	rels.Range(func(_, v any) bool { v.(func())(); return true })
}

// F6: the launcher is gone but its worker is not (it was killed after the grace): `didle stop` must not say
// "stopped".
func TestStopDoesNotClaimStoppedWithSurvivors(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, stateDoc{Schema: 2, State: stRunning, PID: 5, Started: ts(-time.Hour), Updated: ts(0)})), 0o600)
	d.Now = time.Now
	polls := 0
	d.PidAlive = func(int) bool { return polls == 0 } // alive until the first poll
	d.Poll = func() <-chan time.Time { polls++; return time.After(0) }
	d.Orphan = &orphanOps{List: func(string) []procInfo {
		return []procInfo{{PID: 77, Name: "d2d", Start: 1}}
	}}
	d, o, e := sub(d)
	rc := run(context.Background(), []string{"stop"}, d)
	out, errs := o.String(), e.String()
	if rc != exitFail || strings.Contains(out, "didle: stopped") || !strings.Contains(errs, "d2d 77") {
		t.Errorf("rc %d out %q err %q", rc, out, errs)
	}
}

func TestAttentionNamesItsReason(t *testing.T) {
	st := stateDoc{Schema: 2, State: stRunning, PID: 1, Attention: 2, AttentionItems: []AttentionItem{{ID: "a", Text: "Quest step blocked", Hint: "Open the dashboard"}, {ID: "b", Text: "x"}}}
	s := classify(time.Now(), &st, nil, func(int) bool { return true })
	if s.Level != lvAttention || len(s.AttentionItems) != 2 || !strings.Contains(s.Reason, "Quest step blocked (and 1 more)") {
		t.Fatalf("%+v", s)
	}
	h := s.Human()
	if !strings.Contains(h, "needs you: Quest step blocked") || !strings.Contains(h, "hint: Open the dashboard") {
		t.Errorf("human: %s", h)
	}
	d := classify(time.Now(), &stateDoc{State: stRunning, PID: 1, Hero: "death"}, nil, func(int) bool { return true })
	if d.Level != lvAttention || d.Reason == "" {
		t.Errorf("death: %+v", d)
	}
}
