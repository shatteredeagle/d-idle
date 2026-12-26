package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
