package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

func mrow(clvl, xp, kills int) stallRow {
	return stallRow{Msg: "minute", Clvl: clvl, XP: xp, Kills: kills, Area: 2, State: "other", Step: "Chores in town"}
}

func TestStallStopFiresOnFlatXP(t *testing.T) {
	k := newStallStop(300, nil)
	for i := 0; i < 130; i++ { // progress up to minute 130, then flat
		if k.Observe(mrow(5, 1000+i, i)) {
			t.Fatalf("fired while xp moved at %d", i)
		}
	}
	n := 0
	for !k.Observe(mrow(5, 1129, 500+n)) { // kills move, xp does not: the default signal set is xp
		if n++; n > 1000 {
			t.Fatal("never fired")
		}
	}
	if n != 299 {
		t.Fatalf("fired after %d flat lines, want 299 more plus the firing one", n)
	}
	if got := k.Reason(); !strings.HasPrefix(got, scenario.StalledPrefix) || !strings.Contains(got, "other|Chores in town|2") {
		t.Fatalf("reason %q", got)
	}
	if k.Observe(mrow(5, 1129, 0)) {
		t.Fatal("a fired stop fires once")
	}
}

func TestStallStopWindowStartsAfterMinLines(t *testing.T) {
	k := newStallStop(10, nil)
	for i := 0; i < stallMinLines+9; i++ {
		if k.Observe(mrow(1, 100, 0)) {
			t.Fatalf("fired inside the first %d lines (line %d)", stallMinLines, i+1)
		}
	}
	if !k.Observe(mrow(1, 100, 0)) {
		t.Fatal("did not fire a full window after the minimum")
	}
}

func TestStallStopSignalsAndLevelStep(t *testing.T) {
	k := newStallStop(10, []string{"kills"})
	for i := 0; i < 400; i++ {
		if k.Observe(mrow(1, 0, i)) {
			t.Fatal("kills move: no stall")
		}
	}
	k = newStallStop(10, nil)
	for i := 0; i < stallMinLines+5; i++ {
		k.Observe(mrow(5, 9000, 0))
	}
	if k.Observe(mrow(6, 10, 0)) { // a level step with a reset xp bar is progress
		t.Fatal("level step counted as a stall")
	}
	// a death drops xp: regaining it is not new progress
	k = newStallStop(10, nil)
	k.Observe(mrow(5, 9000, 0))
	for i := 0; i < stallMinLines+15; i++ {
		k.Observe(mrow(5, 8000, 0))
	}
	if !k.didFire() {
		t.Fatal("xp below the high-water mark is no progress")
	}
}

func TestStallStopFeedAndPrimary(t *testing.T) {
	line := func(msg string, xp int) []byte {
		b, _ := json.Marshal(map[string]any{"msg": msg, "clvl": 3, "xp": xp})
		return b
	}
	st := newStallStop(5, nil)
	m := primaryStop{primary: newClvlStop(99), stall: st}
	if m.Feed(line("split", 0), time.Time{}) || m.Feed([]byte("not json"), time.Time{}) {
		t.Fatal("non-minute lines must not count")
	}
	fired := false
	for i := 0; i < stallMinLines+10 && !fired; i++ {
		fired = m.Feed(line("minute", 50), time.Time{})
	}
	if !fired || !st.didFire() || m.didFire() {
		t.Fatalf("fired %v stall %v primary %v", fired, st.didFire(), m.didFire())
	}
	r, ok := stallResult(st, filepath.Join(t.TempDir(), "none.bot.log"), scenario.Result{})
	if !ok || r.Status != scenario.Red || !strings.HasPrefix(r.Reason, scenario.StalledPrefix) {
		t.Fatalf("%+v", r)
	}
	if _, ok := stallResult(nil, "", scenario.Result{}); ok {
		t.Fatal("off stop must not judge")
	}
}

func TestBudgetStallValidation(t *testing.T) {
	s := scenario.Scenario{ID: "x", Budget: scenario.Budget{StallLines: -1}}
	if stallStopFor(s.Budget) != nil {
		t.Fatal("negative window is off")
	}
	if stallStopFor(scenario.Budget{StallLines: 300}) == nil {
		t.Fatal("window 300 is on")
	}
}

// TestStallReplayStoredArms replays the stored minute rows of the arms of night 12-23 to 12-26 (zstd logs under
// ~/.cache/andyrecert; skipped when absent): the stop must fire on arms that never killed Andariel after the fire and on
// none that did (lab redesign A.5: seven arms of 65).
func TestStallReplayStoredArms(t *testing.T) {
	if testing.Short() {
		t.Skip("replay of the stored arm logs takes minutes; run without -short")
	}
	if raceEnabled {
		t.Skip("replay of host log files takes minutes and the gate bound is 20 min under -race (docs/process/timing-tests.md)")
	}
	home, _ := os.UserHomeDir()
	logs, _ := filepath.Glob(filepath.Join(home, ".cache", "andyrecert", "night-2026-12-2*", "SX*", "*", "out", "*.bot.log.zst"))
	zstd, err := exec.LookPath("zstd")
	if len(logs) == 0 || err != nil {
		t.Skip("no stored arm logs or no zstd")
	}
	fired, later, total := 0, 0, 0
	for _, f := range logs {
		out, err := exec.Command(zstd, "-dc", f).Output()
		if err != nil {
			continue
		}
		total++
		k := newStallStop(300, nil)
		fireAt, lines := 0, 0
		killed := false // an Andariel split after the fire
		sc := bufio.NewScanner(bytes.NewReader(out))
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			l := sc.Bytes()
			switch {
			case bytes.Contains(l, []byte(`"msg":"minute"`)):
				lines++
				if k.Feed(l, time.Time{}) && fireAt == 0 {
					fireAt = lines
				}
			case bytes.Contains(l, []byte(`"msg":"split"`)) && bytes.Contains(l, []byte(`"id":"andariel"`)):
				if fireAt > 0 {
					killed = true
				}
			}
		}
		if fireAt > 0 {
			fired++
			t.Logf("fires: %s at minute line %d of %d (%s)", f[len(home):], fireAt, lines, k.sig)
			if killed {
				later++
				t.Errorf("fired on an arm that killed afterwards: %s", f)
			}
		}
	}
	t.Logf("replayed %d arms, fired on %d, killed after the fire on %d", total, fired, later)
}

func TestStallHookInertWhenOff(t *testing.T) {
	kw, st := attachStall(nil, scenario.Budget{}, "x.bot.log", func() {})
	if kw != nil || st != nil {
		t.Fatal("StallLines 0 must attach nothing")
	}
	if _, ok := stallResult(st, "", scenario.Result{}); ok {
		t.Fatal("off stop must not judge")
	}
}

func TestStallHookFedReturnsRedSignature(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "a.bot.log")
	kw, st := attachStall(nil, scenario.Budget{StallLines: 5}, trace, func() {})
	if kw == nil || st == nil {
		t.Fatal("StallLines 5 must attach")
	}
	line := []byte(`{"msg":"minute","clvl":3,"xp":50,"area":4,"state":"waiting","step":"Paused"}`)
	for i := 0; i < stallMinLines+6; i++ {
		kw.ks.Feed(line, time.Time{})
	}
	res, ok := stallResult(st, trace, scenario.Result{})
	if !ok || res.Status != scenario.Red || !strings.Contains(res.Reason, "waiting|Paused|4") {
		t.Fatalf("%+v", res)
	}
}

// v2 (card stallv2): rows with the fields the classes read.
func v2row(i int, xp int, state string, mut func(*stallRow)) stallRow {
	r := stallRow{Msg: "minute", Clvl: 5, XP: xp, Gold: 50, Kills: 10, Area: 2, State: state, Step: "Fighting in Blood Moor",
		Input: strconv.Itoa(i*30) + "/0/0"}
	if mut != nil {
		mut(&r)
	}
	return r
}

func v2budget() scenario.Budget { return scenario.Budget{StallLines: 30, StallV2: true} }

// feedV2 plays 100 lines of progress, then n stalled rows built by mut; it returns the stop and whether it fired.
// frozenInput keeps the input counter flat in the progress rows too (the class reads the last 60 rows).
var frozenInput bool

func feedV2(t *testing.T, n int, state string, mut func(i int, r *stallRow)) *stallStop {
	t.Helper()
	k := stallStopFor(v2budget())
	for i := 0; i < 100; i++ {
		if k.Observe(v2row(i, 100+i, "other", func(r *stallRow) {
			if frozenInput {
				r.Input = "3000/0/0"
			}
		})) {
			t.Fatalf("fired while xp moved (%d)", i)
		}
	}
	for i := 0; i < n && !k.fired; i++ {
		j := 100 + i
		k.Observe(v2row(j, 199, state, func(r *stallRow) {
			if mut != nil {
				mut(i, r)
			}
		}))
	}
	return k
}

func TestStallV2Classes(t *testing.T) {
	cases := []struct {
		name  string
		state string
		n     int
		mut   func(i int, r *stallRow)
		want  string
		at    int // stalled rows seen when it fires (the window of 30 active rows, or the wait bound)
	}{
		{"frozen: no actions", "other", 100, func(i int, r *stallRow) { r.Input = "3000/0/0" }, stallFrozen, 30},
		{"livelock: many actions, nothing moves", "other", 100, nil, stallLivelock, 30},
		{"churn: relaunches and arrivals", "other", 100, func(i int, r *stallRow) { r.Restarts, r.Arrivals = i/3, i }, stallChurn, 30},
		{"poverty: held in Paused, poor", "waiting", 300, func(i int, r *stallRow) { r.Step = "Paused"; r.Input = "3000/0/0"; r.Gold = 3 }, stallPoverty, 180},
	}
	for _, c := range cases {
		frozenInput = strings.HasPrefix(c.name, "frozen")
		k := feedV2(t, c.n, c.state, c.mut)
		frozenInput = false
		if !k.fired || k.class != c.want {
			t.Errorf("%s: fired %v class %q, want %q", c.name, k.fired, k.class, c.want)
			continue
		}
		if k.act+k.wait != c.at {
			t.Errorf("%s: fired after %d stalled rows, want %d", c.name, k.act+k.wait, c.at)
		}
		if got := k.Reason(); !strings.HasPrefix(got, scenario.StalledPrefix+c.want+":") || !strings.Contains(got, "|2") {
			t.Errorf("%s: reason %q", c.name, got)
		}
	}
}

func TestStallV2WaitIsExemptUntilBound(t *testing.T) {
	k := feedV2(t, 179, "waiting", func(i int, r *stallRow) { r.Step = "Waiting: Blood Moor banned for 2 more min" })
	if k.fired {
		t.Fatal("a declared wait fired inside its bound")
	}
	k.Observe(v2row(300, 199, "waiting", nil))
	if !k.fired {
		t.Fatal("the wait bound did not fire")
	}
}

func TestStallV2MinLinesAndProgressSignals(t *testing.T) {
	k := stallStopFor(v2budget())
	for i := 0; i < stallV2MinLines-1; i++ {
		if k.Observe(v2row(i, 100, "other", func(r *stallRow) { r.Clvl = 10 })) {
			t.Fatalf("fired inside the first %d lines (%d)", stallV2MinLines, i)
		}
	}
	if !k.Observe(v2row(60, 100, "other", func(r *stallRow) { r.Clvl = 10 })) {
		t.Fatal("no fire at the minimum")
	}
	// gold and kills are progress in v2
	k = stallStopFor(v2budget())
	for i := 0; i < 400; i++ {
		if k.Observe(v2row(i, 100, "other", func(r *stallRow) { r.Kills = i })) {
			t.Fatal("kills moving is progress")
		}
	}
}

func TestStallV2SilentGapWithFakeClock(t *testing.T) {
	k := stallStopFor(v2budget())
	t0 := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	if k.due(t0.Add(time.Hour)) {
		t.Fatal("silent before the first minute line")
	}
	line := []byte(`{"msg":"minute","clvl":3,"xp":50,"area":4,"state":"other","step":"Walking"}`)
	k.Feed(line, t0)
	if k.due(t0.Add(5 * time.Minute)) { // the SXPC6683 gap: flagged, kept
		t.Fatal("a 5 minute gap must not stop the arm")
	}
	if !k.flagged {
		t.Fatal("the half-bound gap is not flagged")
	}
	if !k.due(t0.Add(8*time.Minute)) || k.class != stallSilent {
		t.Fatalf("no SILENT at the bound: class %q", k.class)
	}
	if !strings.HasPrefix(k.Reason(), scenario.StalledPrefix+stallSilent) {
		t.Fatal(k.Reason())
	}
	if v1 := stallStopFor(scenario.Budget{StallLines: 30}); v1.due(t0) || v1.v2 {
		t.Fatal("v1 stays selectable and has no silent bound")
	}
}

// TestStallV2ReplayStoredArms replays the minute rows of the stored arms with the final constants and logs the table
// (skipped without logs or zstd and under -short). Ground truth as in tools/provingground/stallreplay.py: false = the arm
// killed Andariel after the fire, benign = xp moved after the fire, true = neither.
func TestStallV2ReplayStoredArms(t *testing.T) {
	if testing.Short() {
		t.Skip("replay of the stored arm logs takes minutes; run without -short")
	}
	if raceEnabled {
		t.Skip("replay of host log files takes minutes and the gate bound is 20 min under -race (docs/process/timing-tests.md)")
	}
	home, _ := os.UserHomeDir()
	logs, _ := filepath.Glob(filepath.Join(home, ".cache", "andyrecert", "night-2026-12-2*", "SX*", "*", "out", "*.bot.log.zst"))
	plain, _ := filepath.Glob(filepath.Join(home, ".cache", "andyrecert", "night-2026-12-2*", "SX*", "*", "out", "*.bot.log"))
	zstd, err := exec.LookPath("zstd")
	if (len(logs) == 0 && len(plain) == 0) || err != nil {
		t.Skip("no stored arm logs or no zstd")
	}
	var fired, truth, falsef, benign int
	var delays []int
	classes := map[string]int{}
	for _, f := range append(logs, plain...) {
		var data []byte
		if strings.HasSuffix(f, ".zst") {
			data, err = exec.Command(zstd, "-dc", f).Output()
		} else {
			data, err = os.ReadFile(f)
		}
		if err != nil {
			continue
		}
		k := newStallV2(v2budget())
		type rowAt struct{ age, xp int }
		var rows []rowAt
		fireIdx, killedAfter := -1, false
		sc := bufio.NewScanner(bytes.NewReader(data))
		sc.Buffer(nil, 1<<22)
		for sc.Scan() {
			l := sc.Bytes()
			switch {
			case bytes.Contains(l, []byte(`"msg":"minute"`)):
				var r struct {
					Age  int `json:"age"`
					Clvl int `json:"clvl"`
					XP   int `json:"xp"`
				}
				_ = json.Unmarshal(l, &r)
				rows = append(rows, rowAt{r.Age, r.Clvl<<40 | r.XP})
				if k.Feed(l, time.Time{}) && fireIdx < 0 {
					fireIdx = len(rows) - 1
				}
			case fireIdx >= 0 && bytes.Contains(l, []byte(`"combat kill"`)) && bytes.Contains(l, []byte(`"boss":true`)) && bytes.Contains(l, []byte("Andariel")):
				killedAfter = true
			}
		}
		if fireIdx < 0 {
			continue
		}
		fired++
		hi, lastXP := -1, 0
		for i, r := range rows {
			if r.xp > hi {
				hi, lastXP = r.xp, i
			}
		}
		switch {
		case killedAfter:
			falsef++
			t.Errorf("false fire (killed Andariel afterwards): %s row %d %s", f, fireIdx, k.sig)
		case lastXP > fireIdx:
			benign++
			t.Logf("benign fire: %s row %d class %s %s", filepath.Base(f), fireIdx, k.class, k.sig)
		default:
			truth++
			classes[k.class]++
			delays = append(delays, rows[fireIdx].age-rows[lastXP].age)
		}
	}
	sort.Ints(delays)
	med, mx := 0, 0
	if len(delays) > 0 {
		med, mx = delays[len(delays)/2], delays[len(delays)-1]
	}
	t.Logf("replay: fired %d true %d false %d benign %d delay median/max %d/%d virtual min, classes %v", fired, truth, falsef, benign, med, mx, classes)
	if falsef != 0 {
		t.Fatalf("%d false fires", falsef)
	}
}

func TestStallV2EarlyGameFloor(t *testing.T) {
	for _, c := range []struct {
		clvl int
		want bool
	}{{3, false}, {10, true}} {
		k := stallStopFor(v2budget())
		fired := false
		for i := 0; i < 100; i++ {
			fired = k.Observe(v2row(i, 100, "other", func(r *stallRow) { r.Clvl = c.clvl })) || fired
		}
		if fired != c.want {
			t.Errorf("clvl %d: fired %v after 100 stalled lines, want %v", c.clvl, fired, c.want)
		}
	}
}

func TestStallBudgetEnv(t *testing.T) {
	none := func(string) string { return "" }
	row := scenario.Budget{StallLines: 300, StallSignals: "kills"}
	if got := stallBudgetEnv(row, none); got != row {
		t.Fatalf("unset env changed the budget: %+v", got)
	}
	env := map[string]string{"D2SCEN_STALL_V2": "1", "D2SCEN_STALL_LINES": "120", "D2SCEN_STALL_SIGNALS": "xp,gold",
		"D2SCEN_STALL_MIN_LINES": "50", "D2SCEN_STALL_WAIT_LINES": "170", "D2SCEN_STALL_SILENT_MIN": "9"}
	got := stallBudgetEnv(row, func(k string) string { return env[k] })
	want := scenario.Budget{StallLines: 120, StallSignals: "xp,gold", StallV2: true, StallMinLines: 50, StallWaitLines: 170, StallSilentMin: 9}
	if got != want {
		t.Fatalf("env budget %+v, want %+v", got, want)
	}
	if k := stallStopFor(got); k == nil || !k.v2 {
		t.Fatal("env did not select v2")
	}
	// a row with the stop off gets it from the env; junk values leave the row alone
	if stallStopFor(stallBudgetEnv(scenario.Budget{}, func(k string) string { return map[string]string{"D2SCEN_STALL_LINES": "60"}[k] })) == nil {
		t.Fatal("env lines did not switch the stop on")
	}
	if got := stallBudgetEnv(row, func(k string) string {
		if k == "D2SCEN_STALL_SIGNALS" || k == "D2SCEN_STALL_V2" {
			return ""
		}
		return "x"
	}); got != row {
		t.Fatalf("junk env changed the budget: %+v", got)
	}
}
