package main

import (
	"encoding/json"
	"fmt"
	"os"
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
}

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
}

func newStallStop(window int, signals []string) *stallStop {
	if len(signals) == 0 {
		signals = []string{"xp"}
	}
	return &stallStop{window: window, signals: signals, hi: map[string]int{}}
}

// stallStopFor is the stopper of a budget with stall_lines set, nil when the stop is off.
func stallStopFor(b scenario.Budget) *stallStop {
	if b.StallLines <= 0 {
		return nil
	}
	return newStallStop(b.StallLines, b.StallSignalList())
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

// Feed implements stopper: a bot log line; only "minute" lines count.
func (k *stallStop) Feed(line []byte, _ time.Time) bool {
	var r stallRow
	if json.Unmarshal(line, &r) != nil || r.Msg != "minute" {
		return false
	}
	return k.Observe(r)
}

func (k *stallStop) due(time.Time) bool { return false }
func (k *stallStop) didFire() bool      { return k.fired }

// Reason is the RED reason the result carries once the stop fired.
func (k *stallStop) Reason() string {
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
func (m primaryStop) due(now time.Time) bool { return m.primary.due(now) }
func (m primaryStop) didFire() bool          { return m.primary.didFire() }

// attachStall hooks the stall stop of the budget into the run's log watch: onto the running boss or level watch, or a watch of
// its own. It returns the watch to Finish and the stall stop (nil: off). Call it after the other watches started.
func attachStall(kw *killWatch, b scenario.Budget, trace string, stop func()) (*killWatch, *stallStop) {
	st := stallStopFor(b)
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
