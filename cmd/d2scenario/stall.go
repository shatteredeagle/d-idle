package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/scenario"
)

// stallMinLines is how many played minute lines an arm gets before a stall can count (A.5 of the lab redesign: 120).
const stallMinLines = 120

// stallStop is the runner's stall stop (card stallstop). Its clock is the count of PLAYED minute lines of the bot log (one per
// game minute of a game that advances), never the virtual clock: the virtual rule would have stopped six arms that later
// killed (docs/research/lab-redesign-2026-12-26.md A.5). It fires when `window` consecutive minute lines pass with none of the
// signals above its high-water mark; the signature is state|step|area of the last line. It is a plain state machine over
// minute rows, so a test feeds it stored rows with no clock.
type stallStop struct {
	window  int
	signals []string
	lines   int // minute lines seen
	last    int // line number of the last progress
	hi      map[string]int
	row     stallRow
	fired   bool
	sig     string

	// v2 (card stallv2); zero for v1
	v2        bool
	minLines  int
	waitBound int
	silent    time.Duration
	act, wait int // active and waiting rows since the last progress
	ring      []stallRow
	lastFeed  time.Time
	class     string
	flagged   bool
}

// Stall v2 classes.
const (
	stallFrozen   = "FROZEN"   // no actions
	stallLivelock = "LIVELOCK" // many actions, no progress
	stallChurn    = "CHURN"    // relaunch or area churn
	stallPoverty  = "POVERTY"  // held in a wait, poor
	stallSilent   = "SILENT"   // no minute line for the silent bound (wall gap)

	stallV2MinLines  = 60
	stallV2EarlyMin  = 120 // while clvl <= stallV2EarlyClvl: early game is slow (SXAM6212 fired at clvl 3 and went on to clvl 19)
	stallV2EarlyClvl = 5
	stallV2WaitLines = 180
	stallV2SilentMin = 8 // stored arms: longest gap between minute lines 4.64 wall min (131 arms), none at 5 or more
	stallClassRows   = 60
)

// stallRow is the part of a "minute" line the stopper reads (the field names of internal/bot's minute log line).
type stallRow struct {
	Msg   string `json:"msg"`
	Clvl  int    `json:"clvl"`
	XP    int    `json:"xp"`
	Kills int    `json:"kills"`
	Gold  int    `json:"gold"`
	Area  int    `json:"area"`
	State string `json:"state"`
	Step  string `json:"step"`
	// "input" is "keys/clicks/..." cumulative; v2 reads the first number
	Input    string `json:"input"`
	Restarts int    `json:"restarts"`
	Arrivals int    `json:"arrivals"`
}

func (r stallRow) inputs() int {
	n, _, _ := strings.Cut(r.Input, "/")
	v, _ := strconv.Atoi(n)
	return v
}

func newStallStop(window int, signals []string) *stallStop {
	if len(signals) == 0 {
		signals = []string{"xp"}
	}
	return &stallStop{window: window, signals: signals, hi: map[string]int{}}
}

// stallBudgetEnv fills the budget's stall fields from the D2SCEN_STALL_* environment the manifest launcher sets (card
// stallblock); a variable that is set wins over the scenario row, an unset or unparsable one leaves the row as it is.
func stallBudgetEnv(b scenario.Budget, getenv func(string) string) scenario.Budget {
	num := func(name string, dst *int) {
		if n, err := strconv.Atoi(getenv(name)); err == nil && n > 0 {
			*dst = n
		}
	}
	if getenv("D2SCEN_STALL_V2") == "1" {
		b.StallV2 = true
	}
	num("D2SCEN_STALL_LINES", &b.StallLines)
	num("D2SCEN_STALL_MIN_LINES", &b.StallMinLines)
	num("D2SCEN_STALL_WAIT_LINES", &b.StallWaitLines)
	num("D2SCEN_STALL_SILENT_MIN", &b.StallSilentMin)
	if v := getenv("D2SCEN_STALL_SIGNALS"); v != "" {
		b.StallSignals = v
	}
	return b
}

// stallStopFor is the stopper of a budget with stall_lines set, nil when the stop is off.
func stallStopFor(b scenario.Budget) *stallStop {
	if b.StallLines <= 0 {
		return nil
	}
	if b.StallV2 {
		return newStallV2(b)
	}
	return newStallStop(b.StallLines, b.StallSignalList())
}

func newStallV2(b scenario.Budget) *stallStop {
	sig := b.StallSignalList()
	if len(sig) == 0 {
		sig = []string{"xp", "gold", "kills"}
	}
	k := newStallStop(b.StallLines, sig)
	k.v2 = true
	k.minLines, k.waitBound = stallV2MinLines, stallV2WaitLines
	k.silent = stallV2SilentMin * time.Minute
	if b.StallMinLines > 0 {
		k.minLines = b.StallMinLines
	}
	if b.StallWaitLines > 0 {
		k.waitBound = b.StallWaitLines
	}
	if b.StallSilentMin > 0 {
		k.silent = time.Duration(b.StallSilentMin) * time.Minute
	}
	return k
}

func (r stallRow) value(sig string) int {
	switch sig {
	case "xp":
		return r.Clvl<<40 | r.XP // a level step counts even when xp reads lower after it
	case "kills":
		return r.Kills
	case "gold":
		return r.Gold
	case "area":
		return r.Area
	}
	return 0
}

// Observe takes one minute row and reports whether the stall stop fires now.
func (k *stallStop) Observe(r stallRow) bool {
	if k.fired {
		return false
	}
	k.lines++
	k.row = r
	if k.v2 {
		return k.observeV2(r)
	}
	moved := false
	for _, sg := range k.signals {
		v := r.value(sg)
		if sg == "area" { // the area is a position, not a count: any change is progress
			if k.lines == 1 || v != k.hi[sg] {
				moved = true
			}
			k.hi[sg] = v
		} else if v > k.hi[sg] {
			k.hi[sg], moved = v, true
		}
	}
	if moved || k.last == 0 {
		k.last = k.lines
	}
	since := k.lines - max(k.last, stallMinLines)
	if since >= k.window {
		k.fired = true
		k.sig = fmt.Sprintf("%s|%s|%d", r.State, r.Step, r.Area)
		return true
	}
	return false
}

// observeV2 is the state-aware window: progress is a high-water of any signal, waiting rows count apart.
func (k *stallStop) observeV2(r stallRow) bool {
	if k.ring = append(k.ring, r); len(k.ring) > stallClassRows {
		k.ring = k.ring[1:]
	}
	moved := k.lines == 1
	for _, sg := range k.signals {
		if v := r.value(sg); v > k.hi[sg] {
			k.hi[sg], moved = v, true
		}
	}
	if moved {
		k.last, k.act, k.wait = k.lines, 0, 0
		return false
	}
	if r.State == "waiting" {
		k.wait++
	} else {
		k.act++
	}
	if k.lines < k.minLines || (r.Clvl <= stallV2EarlyClvl && k.lines < max(k.minLines, stallV2EarlyMin)) || (k.act < k.window && k.wait < k.waitBound) {
		return false
	}
	k.fire(k.classify())
	return true
}

func (k *stallStop) fire(class string) {
	k.fired, k.class = true, class
	k.sig = fmt.Sprintf("%s|%s|%d", k.row.State, k.row.Step, k.row.Area)
}

// classify reads the last stallClassRows rows: rates per row, calibrated on the stored arms (docs: stallreplay.py).
func (k *stallStop) classify() string {
	seg := k.ring
	n := float64(max(1, len(seg)-1))
	waits := 0
	for _, r := range seg {
		if r.State == "waiting" {
			waits++
		}
	}
	first, last := seg[0], seg[len(seg)-1]
	if float64(waits) >= 0.5*float64(len(seg)) {
		if last.Gold < 200 {
			return stallPoverty
		}
		return stallFrozen
	}
	if float64(last.Restarts-first.Restarts)/n >= 0.1 || float64(last.Arrivals-first.Arrivals)/n >= 0.3 {
		return stallChurn
	}
	if float64(last.inputs()-first.inputs())/n >= 5 {
		return stallLivelock
	}
	return stallFrozen
}

// Feed implements stopper: a bot log line; only "minute" lines count.
func (k *stallStop) Feed(line []byte, now time.Time) bool {
	var r stallRow
	if json.Unmarshal(line, &r) != nil || r.Msg != "minute" {
		return false
	}
	k.lastFeed = now
	return k.Observe(r)
}

// due is the v2 wall-gap trigger: no minute line for the silent bound after the first one (class SILENT).
func (k *stallStop) due(now time.Time) bool {
	if !k.v2 || k.fired || k.silent <= 0 || k.lines == 0 || k.lastFeed.IsZero() {
		return false
	}
	gap := now.Sub(k.lastFeed)
	if gap >= k.silent/2 && !k.flagged { // a gap of half the bound is flagged, the arm is kept (SXPC6683 recovered from 4.6 min)
		k.flagged = true
		fmt.Fprintf(os.Stderr, "stall: no minute line for %s (silent bound %s)\n", gap.Round(time.Second), k.silent)
	}
	if gap < k.silent {
		return false
	}
	k.fire(stallSilent)
	return true
}
func (k *stallStop) didFire() bool { return k.fired }

// Reason is the RED reason the result carries once the stop fired.
func (k *stallStop) Reason() string {
	if k.v2 {
		return fmt.Sprintf("%s%s: no progress of %v for %d active or %d waiting rows (after minute %d, silent bound %s); state|step|area %s",
			scenario.StalledPrefix, k.class, k.signals, k.act, k.wait, k.last, k.silent, k.sig)
	}
	return fmt.Sprintf("%sno %v progress in %d played minutes (after minute %d); state|step|area %s",
		scenario.StalledPrefix, k.signals, k.window, k.last, k.sig)
}

// primaryStop feeds the run's own stopper (boss kill, level) and the stall stop from one log tail. didFire reports the primary
// alone, so the code that reads "the run ended on the kill" is unchanged; the stall stop is asked through its own didFire.
type primaryStop struct {
	primary stopper
	stall   *stallStop
}

func (m primaryStop) Feed(line []byte, now time.Time) bool {
	a := m.primary.Feed(line, now)
	return m.stall.Feed(line, now) || a
}
func (m primaryStop) due(now time.Time) bool { return m.primary.due(now) || m.stall.due(now) }
func (m primaryStop) didFire() bool          { return m.primary.didFire() }

// attachStall hooks the stall stop of the budget into the run's log watch: onto the running boss or level watch, or a watch of
// its own. It returns the watch to Finish and the stall stop (nil: off). Call it after the other watches started.
func attachStall(kw *killWatch, b scenario.Budget, trace string, stop func()) (*killWatch, *stallStop) {
	st := stallStopFor(stallBudgetEnv(b, os.Getenv))
	if st == nil {
		return kw, nil
	}
	if kw == nil {
		kw = newKillWatch(trace, st, stop)
		kw.Start()
		return kw, st
	}
	kw.mu.Lock()
	kw.ks = primaryStop{primary: kw.ks, stall: st}
	kw.mu.Unlock()
	return kw, st
}

// stallResult is the RED result of a run the stall stop ended: the minutes it played come from its pace lines, the reason
// carries the signature. ok is false when the stop did not fire.
func stallResult(st *stallStop, trace string, res scenario.Result) (scenario.Result, bool) {
	if st == nil || !st.didFire() {
		return res, false
	}
	lb, _ := os.ReadFile(trace)
	res.VirtualMin = lastVirtualMin(lb)
	return withVerdict(res, scenario.Result{Status: scenario.Red, Reason: st.Reason()}), true
}
