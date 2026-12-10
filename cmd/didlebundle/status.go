package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// didle status and didle stop (docs/standalone-bundle.md, "Status and stop"). Both read only the files in the data
// folder: neither needs the dashboard token, and neither prints it.

const (
	exitStarting = 3 // status: starting, stopping or not answering
	exitStopped  = 4 // status: not running, last exit clean (or never ran); stop: nothing to stop
	exitCrashed  = 5 // status: the launcher died without a clean exit
)

// Status levels. A front end derives its icon and wording from these only.
const (
	lvStopped      = "stopped"
	lvStarting     = "starting"
	lvRunning      = "running"
	lvGame         = "game"            // running, the hero is stalled or recovering (informational)
	lvAttention    = "needs-attention" // a question for the player, or the hero died
	lvUpdateReady  = "update-ready"
	lvUnresponsive = "unresponsive"
	lvStopping     = "stopping"
	lvCrashed      = "crashed"
)

// Status is the JSON of `didle status --json` (schema 1). Fields never carry the dashboard token.
type Status struct {
	Schema          int             `json:"schema"`
	Level           string          `json:"level"`
	Running         bool            `json:"running"`
	Summary         string          `json:"summary"`
	PID             int             `json:"pid,omitempty"`
	Version         string          `json:"version,omitempty"`
	Dashboard       string          `json:"dashboard,omitempty"`
	Ports           *Ports          `json:"ports,omitempty"`
	Started         string          `json:"started,omitempty"`
	UptimeSec       int64           `json:"uptime_sec,omitempty"`
	HeartbeatAgeSec *int64          `json:"heartbeat_age_sec,omitempty"` // nil: a schema 1 launcher has no heartbeat
	Game            string          `json:"game,omitempty"`
	Hero            string          `json:"hero,omitempty"`
	Attention       int             `json:"attention,omitempty"`
	AttentionItems  []AttentionItem `json:"attention_items,omitempty"` // what each one is, with a hint (state_schema 2, additive)
	Reason          string          `json:"reason,omitempty"`
	LastExit        *lastExit       `json:"last_exit,omitempty"`
	LogDir          string          `json:"log_dir,omitempty"`
	StateSchema     int             `json:"state_schema,omitempty"`
	Orphans         []Orphan        `json:"orphans,omitempty"` // processes of this data folder that run without a launcher
	code            int
}

// Orphan is a leftover process of a launcher that died (orphans.go).
type Orphan struct {
	Name string `json:"name"`
	PID  int    `json:"pid"`
}

// Code is the exit code of `didle status` for this state (docs/standalone-bundle.md).
func (s Status) Code() int { return s.code }

// classify turns the two files and a pid check into one Status. st is nil when state.json is absent; le is nil when
// last-exit.json is absent or unreadable. A state file whose pid is dead is stale: the launcher died without
// removing it, which is a crash by definition (a clean stop removes the file).
func classify(now time.Time, st *stateDoc, le *lastExit, alive func(int) bool) Status {
	s := Status{Schema: 1, LastExit: le}
	if st == nil {
		if le != nil && le.Code != 0 {
			return s.finish(lvCrashed, exitCrashed, "crashed: the last run ended with an error: "+le.Reason)
		}
		return s.finish(lvStopped, exitStopped, "not running")
	}
	s.PID, s.Version, s.Dashboard, s.Started, s.Game = st.PID, st.Version, st.Dashboard, st.Started, st.Game
	s.Hero, s.Attention, s.AttentionItems, s.StateSchema = st.Hero, st.Attention, st.AttentionItems, st.Schema
	p := st.Ports
	s.Ports = &p
	if !alive(st.PID) {
		s.Reason = "the launcher died without a clean exit (pid " + fmt.Sprint(st.PID) + " is gone)"
		if le != nil && le.Code != 0 && le.PID == st.PID {
			s.Reason = le.Reason
		}
		return s.finish(lvCrashed, exitCrashed, "crashed: "+s.Reason)
	}
	if t, err := time.Parse(time.RFC3339, st.Started); err == nil && now.After(t) {
		s.UptimeSec = int64(now.Sub(t).Seconds())
	}
	if st.Updated != "" {
		if t, err := time.Parse(time.RFC3339, st.Updated); err == nil {
			age := int64(now.Sub(t).Seconds())
			if age < 0 {
				age = 0
			}
			s.HeartbeatAgeSec = &age
			if now.Sub(t) > HeartbeatStale {
				return s.finish(lvUnresponsive, exitStarting, fmt.Sprintf("not answering (no heartbeat for %ds)", age))
			}
		}
	}
	switch {
	case st.State == stStopping:
		return s.finish(lvStopping, exitStarting, "stopping (saving the hero)")
	case st.State == stStarting:
		return s.finish(lvStarting, exitStarting, "starting")
	case st.Attention > 0 || st.Hero == "death":
		switch {
		case len(st.AttentionItems) > 0:
			s.Reason = st.AttentionItems[0].Text
			if len(st.AttentionItems) > 1 {
				s.Reason += fmt.Sprintf(" (and %d more)", len(st.AttentionItems)-1)
			}
		case st.Hero == "death":
			s.Reason = "the hero died; the bot is recovering it"
		}
		return s.finish(lvAttention, exitOK, "running, needs your attention")
	case st.Update == "ready":
		return s.finish(lvUpdateReady, exitOK, "running, an update is ready")
	case st.Hero == "stall" || st.Hero == "recovery":
		return s.finish(lvGame, exitOK, "running ("+st.Hero+")")
	}
	return s.finish(lvRunning, exitOK, "running")
}

func (s Status) finish(level string, code int, summary string) Status {
	s.Level, s.code, s.Summary = level, code, summary
	s.Running = code == exitOK || level == lvStarting || level == lvStopping || level == lvUnresponsive
	return s
}

// load reads the files of one data folder. A missing folder or file is "never ran"; an unreadable state file counts as
// stale (nil state with a reason is not enough to call it running).
//
// The single-instance lock decides whether a launcher exists at all (the kernel drops it with the process), the pid
// check only then. A pid alone is not an identity: after a reboot the old pid belongs to some other program, and a
// state.json pointing at it must not block a start (security review F4).
func loadStatus(dataDir string, now time.Time, alive func(int) bool, held func(string) bool, logDir string) Status {
	var stp *stateDoc
	st, err := readState(filepath.Join(dataDir, "state.json"))
	badState := err != nil && !missing(err)
	if err == nil {
		stp = &st
	}
	var lep *lastExit
	if le, err := readLastExit(filepath.Join(dataDir, "last-exit.json")); err == nil {
		lep = &le
	}
	var s Status
	if badState {
		s = Status{Schema: 1, LastExit: lep}.finish(lvCrashed, exitCrashed, "crashed: state.json is unreadable ("+err.Error()+")")
		s.Reason = "state.json is unreadable"
	} else if stp != nil && !held(dataDir) {
		reused := alive(stp.PID)
		s = classify(now, stp, lep, func(int) bool { return false })
		if reused {
			s.Reason = fmt.Sprintf("no launcher holds the data lock (pid %d belongs to another program)", stp.PID)
			s.Summary = "crashed: " + s.Reason
		}
	} else {
		s = classify(now, stp, lep, alive)
	}
	if s.Level == lvCrashed || s.Level == lvUnresponsive {
		s.LogDir = logDir
	}
	return s
}

// Human is the text of `didle status`: one line, plus the reason and the log folder when something is wrong.
func (s Status) Human() string {
	var b strings.Builder
	b.WriteString("didle: " + s.Summary)
	if s.Level != lvStopped && s.Level != lvCrashed && s.PID != 0 {
		fmt.Fprintf(&b, " (pid %d", s.PID)
		if s.Version != "" {
			b.WriteString(", " + s.Version)
		}
		if s.UptimeSec > 0 {
			b.WriteString(", up " + (time.Duration(s.UptimeSec) * time.Second).String())
		}
		b.WriteString(")")
	}
	b.WriteString("\n")
	if s.Dashboard != "" && s.Running {
		fmt.Fprintf(&b, "dashboard: %s (run didle --open for the login link)\n", s.Dashboard)
	}
	if s.Level == lvAttention {
		for _, it := range s.AttentionItems {
			fmt.Fprintf(&b, "needs you: %s\n", it.Text)
			if it.Hint != "" {
				fmt.Fprintf(&b, "  hint: %s\n", it.Hint)
			}
		}
		if len(s.AttentionItems) == 0 && s.Reason != "" {
			fmt.Fprintf(&b, "needs you: %s\n", s.Reason)
		}
	}
	if s.Level == lvCrashed && s.LastExit != nil && s.LastExit.Time != "" {
		fmt.Fprintf(&b, "last exit: %s, code %d\n", s.LastExit.Time, s.LastExit.Code)
	}
	if s.LogDir != "" {
		fmt.Fprintf(&b, "logs: %s\n", s.LogDir)
	}
	return b.String()
}

// status is loadStatus plus the orphan scan: when no launcher runs but its programs do (a kill -9 leaves d2d and the
// tap), the state is crashed, whatever the files say, and the pids are named.
func (d deps) status(dataDir string) Status {
	s := loadStatus(dataDir, d.clock(), d.alive(), d.lockHeld(), filepath.Join(dataDir, "logs"))
	if s.Running {
		return s
	}
	ps := d.orphans().list(dataDir)
	if len(ps) == 0 {
		return s
	}
	for _, p := range ps {
		s.Orphans = append(s.Orphans, Orphan{Name: p.Name, PID: p.PID})
	}
	if s.Reason == "" {
		s.Reason = "no launcher runs"
	}
	s.LogDir = filepath.Join(dataDir, "logs")
	note := "its processes still run (" + orphanNote(ps) + "); didle stop ends them"
	return s.finish(lvCrashed, exitCrashed, "crashed: "+s.Reason+"; "+note)
}

func (d deps) clock() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// lockHeld reports whether a launcher holds the data lock. A test that fakes the pid check without the lock means
// "a launcher runs", so the lock is not asked then.
func (d deps) lockHeld() func(string) bool {
	switch {
	case d.LockHeld != nil:
		return d.LockHeld
	case d.PidAlive != nil:
		return func(string) bool { return true }
	}
	return lockHeld
}

func (d deps) alive() func(int) bool {
	if d.PidAlive != nil {
		return d.PidAlive
	}
	return pidAlive
}

// cmdStatus prints the status of the launcher that owns dataDir. It never creates the folder.
func cmdStatus(d deps, dataDir string, asJSON bool) int {
	s := d.status(dataDir)
	if asJSON {
		b, _ := json.MarshalIndent(s, "", "  ")
		fmt.Fprintf(d.Stdout, "%s\n", b)
	} else {
		fmt.Fprint(d.Stdout, s.Human())
	}
	return s.Code()
}

// stopSlack is how long past the bot's save grace `didle stop` keeps waiting before it reports a failure.
var stopSlack = 15 * time.Second

const stopRequestFile = "stop.request"

// cmdStop asks the running launcher to stop through its normal ordered stop (the bot saves and quits d2d through the
// tap, then the tap ends) and waits until it is gone. The request is a file in the owner-only data folder, so it works
// the same on Windows, where no console signal can reach a launcher without a window.
func cmdStop(ctx context.Context, d deps, dataDir string, grace time.Duration) int {
	s := d.status(dataDir)
	if len(s.Orphans) > 0 {
		return d.stopOrphans(dataDir, s, grace)
	}
	switch {
	case s.Level == lvStopped:
		fmt.Fprintln(d.Stdout, "didle: not running, nothing to stop")
		return exitStopped
	case s.Level == lvCrashed:
		fmt.Fprintf(d.Stdout, "didle: not running (%s); nothing to stop\n", s.Summary)
		return exitStopped
	case s.StateSchema < 2:
		fmt.Fprintf(d.Stderr, "didle: the running launcher (pid %d) is older and cannot be stopped this way; press Ctrl+C in its window\n", s.PID)
		return exitFail
	}
	file := filepath.Join(dataDir, stopRequestFile)
	if err := os.WriteFile(file, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0o600); err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot ask the launcher to stop: %v\n", err)
		return exitFail
	}
	fmt.Fprintf(d.Stdout, "didle: stopping (pid %d); the bot saves the hero first\n", s.PID)
	deadline := d.clock().Add(grace + stopSlack)
	for {
		if !d.alive()(s.PID) {
			// "stopped" means the programs are gone too, not only the launcher (F6).
			if left := d.orphans().list(dataDir); len(left) > 0 {
				fmt.Fprintf(d.Stderr, "didle: the launcher ended but its processes still run: %s; run didle stop again\n", orphanNote(left))
				return exitFail
			}
			fmt.Fprintln(d.Stdout, "didle: stopped")
			return exitOK
		}
		if !d.clock().Before(deadline) {
			_ = os.Remove(file)
			fmt.Fprintf(d.Stderr, "didle: the launcher (pid %d) did not stop in time; check %s\n", s.PID, filepath.Join(dataDir, "logs"))
			return exitFail
		}
		select {
		case <-ctx.Done():
			return exitFail
		case <-d.poll():
		}
	}
}

func (d deps) poll() <-chan time.Time {
	if d.Poll != nil {
		return d.Poll()
	}
	return time.After(200 * time.Millisecond)
}

func (d deps) beat() <-chan time.Time {
	if d.Beat != nil {
		return d.Beat()
	}
	return time.After(time.Second)
}

// stopOrphans is `didle stop` when no launcher runs but its processes do: the ordered stop, bot first.
func (d deps) stopOrphans(dataDir string, s Status, grace time.Duration) int {
	fmt.Fprintf(d.Stdout, "didle: no launcher runs, but %d of its processes do (%s); ending them, the bot first\n", len(s.Orphans), orphanNote(d.orphans().list(dataDir)))
	left := d.orphans().sweep(dataDir, grace, func(f string, a ...any) { fmt.Fprintf(d.Stdout, "didle: "+f+"\n", a...) })
	if len(left) > 0 {
		fmt.Fprintf(d.Stderr, "didle: still running: %s; end them yourself (kill <pid>) before starting again\n", orphanNote(left))
		return exitFail
	}
	fmt.Fprintln(d.Stdout, "didle: stopped")
	return exitOK
}
