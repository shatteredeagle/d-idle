package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Orphans: children of a launcher that died without its clean stop (kill -9, power loss). On Linux Pdeathsig ends the
// bot when the launcher dies, but d2d is the bot's own child and the tap is deliberately left alone (it carries the
// bot's save-and-quit, proc_linux.go), so a crashed launcher can leave processes that hold the hero's save. Windows
// has no orphans (the job object kills the whole tree), so the scan there returns nothing.
//
// A process counts as ours only when ALL of these hold (never a pid alone, pids are reused):
//   - its program is one of d2bot, d2dview or d2d,
//   - its environment carries DIDLE_DATA equal to this data folder (the launcher puts it in every child's
//     environment and d2d inherits it from the bot),
//   - it is checked again, with the same start time, right before every signal.

// procInfo is one process of the scan. Start is the kernel's start time of the process (clock ticks since boot on
// Linux); a reused pid has another one.
type procInfo struct {
	PID   int
	Name  string // d2bot, d2dview or d2d
	Start uint64
}

// orphanOps are the seams of the sweep; the real ones are in orphans_linux.go, tests use fakes.
type orphanOps struct {
	List   func(dataDir string) []procInfo // processes that belong to this data folder, nothing else
	Signal func(pid int, sig syscall.Signal) error
	After  func(time.Duration) <-chan time.Time
	Poll   time.Duration
}

// stopOrder is the order of the ordered stop: the bot first and alone (it saves and quits d2d through the tap), then
// the engine, then the tap.
var stopOrder = []string{"d2bot", "d2d", "d2dview"}

func pidList(ps []procInfo) string {
	var b []string
	for _, p := range ps {
		b = append(b, fmt.Sprintf("%s %d", p.Name, p.PID))
	}
	return strings.Join(b, ", ")
}

func (o *orphanOps) list(dataDir string) []procInfo {
	if o == nil || o.List == nil {
		return nil
	}
	return o.List(dataDir)
}

// sweep ends the orphans of dataDir in the stop order and returns the ones that are still alive. Each group gets
// SIGTERM, then grace (the bot) or a few seconds (the rest) to go, then SIGKILL. A d2d killed that way may lose the
// moments since its last autosave (U); the bot, which saves, is asked first and given the full grace.
func (o *orphanOps) sweep(dataDir string, grace time.Duration, logf func(string, ...any)) []procInfo {
	if o == nil || o.List == nil {
		return nil
	}
	for _, name := range stopOrder {
		wait := 5 * time.Second
		if name == "d2bot" {
			wait = grace
		}
		o.end(dataDir, name, wait, logf)
	}
	return o.List(dataDir)
}

func (o *orphanOps) end(dataDir, name string, wait time.Duration, logf func(string, ...any)) {
	group := func() []procInfo {
		var g []procInfo
		for _, p := range o.List(dataDir) { // a fresh scan every time: the identity is re-checked before each signal
			if p.Name == name {
				g = append(g, p)
			}
		}
		return g
	}
	g := group()
	if len(g) == 0 {
		return
	}
	first := map[int]uint64{}
	for _, p := range g {
		first[p.PID] = p.Start
		logf("ending the leftover %s (pid %d) of a launcher that died", p.Name, p.PID)
		_ = o.Signal(p.PID, syscall.SIGTERM)
	}
	deadline := o.After(wait)
	poll := o.Poll
	if poll <= 0 {
		poll = 200 * time.Millisecond
	}
	for len(group()) > 0 {
		select {
		case <-deadline:
			for _, p := range group() {
				if first[p.PID] != p.Start {
					continue // not the process we asked: the pid was reused
				}
				logf("%s (pid %d) did not stop in time; killing it", p.Name, p.PID)
				_ = o.Signal(p.PID, syscall.SIGKILL)
			}
			// SIGKILL cannot be ignored; the next scan shows whether the kernel has reaped them.
			for i := 0; i < 25 && len(group()) > 0; i++ {
				<-o.After(poll)
			}
			return
		case <-o.After(poll):
		}
	}
}

// orphanNote names the leftovers by pid order, for status and the refusal message.
func orphanNote(ps []procInfo) string {
	s := slices.Clone(ps)
	slices.SortFunc(s, func(a, b procInfo) int { return a.PID - b.PID })
	return pidList(s)
}

func (d deps) orphans() *orphanOps {
	if d.Orphan != nil {
		return d.Orphan
	}
	return realOrphanOps(filepath.Dir(d.Exe))
}
