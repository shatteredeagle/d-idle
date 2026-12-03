package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBackgroundArgs(t *testing.T) {
	cases := []struct {
		in   []string
		open bool
		want []string
	}{
		{[]string{"--background"}, false, []string{"--console"}},
		{nil, true, []string{"--console", "--open"}},
		{[]string{"--data", "/d", "--background", "--open"}, true, []string{"--data", "/d", "--console", "--open"}},
		{[]string{"--console", "--background"}, false, []string{"--console"}},
	}
	for _, c := range cases {
		if got := backgroundArgs(c.in, c.open); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v -> %v, want %v", c.in, got, c.want)
		}
	}
}

type spawnRec struct {
	mu   sync.Mutex
	exe  string
	args []string
	log  string
	data string
	pid  int
}

func (s *spawnRec) spawn(exe string, args []string, log string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exe, s.args, s.log = exe, args, log
	if s.data != "" { // the child "starts": it writes its state file
		_ = os.MkdirAll(s.data, 0o700)
		b, _ := json.Marshal(stateDoc{Schema: 2, State: stStarting, PID: s.pid, Dashboard: "http://127.0.0.1:1", Started: ts(0), Updated: ts(0)})
		_ = os.WriteFile(filepath.Join(s.data, "state.json"), b, 0o600)
	}
	return s.pid, nil
}

func bgDeps(t *testing.T) (deps, string, *spawnRec) {
	d, _, _, _, _ := setupMachine(t)
	d.Poll = fast
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	return d, data, &spawnRec{pid: 4242, data: data}
}

func TestStartBackgroundSpawnsHiddenCopy(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.Spawn = sp.spawn
	d.PidAlive = func(p int) bool { return p == 4242 }
	d, out, _ := sub(d)
	if rc := startBackground(d, []string{"--background"}, data, false, false); rc != exitOK {
		t.Fatalf("rc %d", rc)
	}
	if sp.exe != d.Exe || !reflect.DeepEqual(sp.args, []string{"--console"}) || filepath.Base(sp.log) != "didle.log" {
		t.Errorf("spawn %q %v %q", sp.exe, sp.args, sp.log)
	}
	if !strings.Contains(out.String(), "started in the background (pid 4242)") {
		t.Errorf("out %s", out)
	}
}

func TestStartBackgroundChildDiesAndAlreadyRunning(t *testing.T) {
	d, data, sp := bgDeps(t)
	sp.data = "" // the child never writes a state file
	d.Spawn = sp.spawn
	d.PidAlive = func(int) bool { return false }
	d2, _, errb := sub(d)
	if rc := startBackground(d2, nil, data, false, false); rc != exitFail || !strings.Contains(errb.String(), "ended before it started") {
		t.Errorf("dead child: %d %s", rc, errb)
	}
	// a launcher already runs: no second copy, and a double-click opens the dashboard
	_ = os.MkdirAll(data, 0o700)
	b, _ := json.Marshal(stateDoc{Schema: 2, State: stRunning, PID: 77, Dashboard: "http://127.0.0.1:9", Started: ts(-time.Hour), Updated: ts(0)})
	writeFile(t, filepath.Join(data, "state.json"), string(b), 0o600)
	writeFile(t, filepath.Join(data, "watch.token"), "tok-abcdefghijklmnop", 0o600)
	d.PidAlive = func(p int) bool { return p == 77 }
	var opened string
	d.Open = func(u string) { opened = u }
	d.Now = func() time.Time { return time.Now() }
	spawned := false
	d.Spawn = func(string, []string, string) (int, error) { spawned = true; return 1, nil }
	d3, out, _ := sub(d)
	if rc := startBackground(d3, nil, data, true, true); rc != exitOK || spawned || opened != "http://127.0.0.1:9/watch?t=tok-abcdefghijklmnop" {
		t.Errorf("already running: rc %d spawned %v opened %q", rc, spawned, opened)
	}
	if strings.Contains(out.String(), "tok-abcdefghijklmnop") {
		t.Error("the token was printed")
	}
}

func TestCmdOpen(t *testing.T) {
	d, data, _ := bgDeps(t)
	d.PidAlive = func(int) bool { return true }
	d2, _, errb := sub(d)
	if rc := cmdOpen(d2, data); rc != exitStopped {
		t.Errorf("not running: %d %s", rc, errb)
	}
	_ = os.MkdirAll(data, 0o700)
	b, _ := json.Marshal(stateDoc{Schema: 2, State: stStarting, PID: 5, Dashboard: "http://127.0.0.1:9", Started: ts(-time.Hour), Updated: ts(0)})
	writeFile(t, filepath.Join(data, "state.json"), string(b), 0o600)
	d.Now = time.Now
	d3, _, errb3 := sub(d)
	d3.Open = func(string) { t.Error("opened without a token") }
	if rc := cmdOpen(d3, data); rc != exitStarting || !strings.Contains(errb3.String(), "no token yet") {
		t.Errorf("no token: %d %s", rc, errb3)
	}
}

// Through run(): double-click hides when the settings are complete, stays visible for the first-run questions,
// --console never hides, --background without a hero is refused.
func TestRunBackgroundSelection(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.Spawn = sp.spawn
	d.PidAlive = func(p int) bool { return p == 4242 }
	d.DoubleClick = func() bool { return true }
	d.Now = time.Now
	game := filepath.Join(t.TempDir(), "g")
	_ = os.MkdirAll(data, 0o700)
	// first run, nothing remembered: a double-click must not hide the questions' console
	spawned := 0
	d.Spawn = func(e string, a []string, l string) (int, error) { spawned++; return sp.spawn(e, a, l) }
	d1, _, errb := sub(d)
	d1.Stdin = nil
	if rc := run(context.Background(), []string{"--check"}, d1); rc != exitSetup || spawned != 0 {
		t.Errorf("--check: rc %d spawned %d %s", rc, spawned, errb)
	}
	if rc := run(context.Background(), []string{"--background"}, d1); rc != exitSetup || !strings.Contains(errb.String(), "first-run questions") || spawned != 0 {
		t.Errorf("--background without hero: rc %d spawned %d %s", rc, spawned, errb)
	}
	writeFile(t, filepath.Join(data, "didle.json"), `{"schema":1,"game":"`+filepath.ToSlash(game)+`","name":"Zapp","class":4}`, 0o600)
	d2, _, _ := sub(d)
	if rc := run(context.Background(), nil, d2); rc != exitOK || spawned != 1 || !reflect.DeepEqual(sp.args, []string{"--console", "--open"}) {
		t.Errorf("double-click: rc %d spawned %d args %v", rc, spawned, sp.args)
	}
	_ = os.Remove(filepath.Join(data, "state.json"))
	if rc := run(context.Background(), []string{"--background"}, d2); rc != exitOK || spawned != 2 || !reflect.DeepEqual(sp.args, []string{"--console"}) {
		t.Errorf("--background: rc %d spawned %d args %v", rc, spawned, sp.args)
	}
	_ = os.Remove(filepath.Join(data, "state.json"))
	spawned = 0
	d4, _, _ := sub(d)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	run(ctx, []string{"--console"}, d4)
	if spawned != 0 {
		t.Error("--console still went to the background")
	}
}
