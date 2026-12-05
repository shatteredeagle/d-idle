package journal

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/attempt"
)

// Attempt is one boss attempt with its class (internal/attempt, docs/journal.md "Attempt classes").
type Attempt struct {
	T      time.Time `json:"t"`
	Boss   string    `json:"boss"`
	Path   string    `json:"path"` // board or leveler
	Class  string    `json:"class"`
	Cause  string    `json:"cause,omitempty"`
	Detail string    `json:"detail,omitempty"`
	Killed bool      `json:"killed,omitempty"`
	Why    string    `json:"why,omitempty"`
	From   string    `json:"from,omitempty"` // event, boss-run, derived (a log without class fields)
}

// attemptOfRun reads one `boss run` line: the class fields when the bot wrote them, else the class derived from the old
// fields (killed, err, phases) by the same rule, so an old log reads the same way.
func attemptOfRun(t time.Time, l Line) Attempt {
	a := Attempt{T: t, Boss: l.Get("boss"), Path: firstOf(l.Get("path"), attempt.PathBoard), Killed: l.Get("killed") == "true"}
	if c := l.Get("class"); c != "" {
		a.Class, a.Cause, a.Detail, a.From = c, l.Get("cause"), l.Get("detail"), "boss-run"
		return a
	}
	var ph []string
	if p := l.Get("phases"); p != "" {
		ph = strings.Split(p, ",")
	}
	r := attempt.Classify(attempt.Input{Killed: a.Killed, Err: l.Get("err"), Phases: ph})
	a.Class, a.Cause, a.Detail, a.Why, a.From = r.Class, r.Cause, r.Detail, r.Why, "derived"
	return a
}

// finishAttempts settles Attempts: the `journal ev=attempt` lines when the log has any, else the `boss run` lines. A line
// whose class is outside the closed set is reported as void/harness, never trusted as power.
func (m *Model) finishAttempts() {
	src, from := m.runAtt, ""
	if len(m.evAtt) > 0 {
		src, from = m.evAtt, "event"
	}
	m.Attempts = m.Attempts[:0]
	for _, a := range src {
		if !attempt.Valid(a.Class, a.Cause, a.Detail) {
			a.Why = fmt.Sprintf("unknown class %q/%q/%q in the log: %s", a.Class, a.Cause, a.Detail, a.Why)
			a.Class, a.Cause, a.Detail = attempt.Void, attempt.Harness, ""
		}
		if from != "" {
			a.From = from
		}
		m.Attempts = append(m.Attempts, a)
	}
}

// NeverStarted lists the standing reasons a boss quest has not started at the end of the log (class behaviour, cause
// never_started; detail gate, park or hold), one per quest or hold, from the same state `d2why` prints as held back.
func (m *Model) NeverStarted() []Attempt {
	var out []Attempt
	for q, g := range m.gates {
		if !g.met {
			out = append(out, Attempt{Boss: q, Class: attempt.Behaviour, Cause: attempt.NeverStarted, Detail: "gate", Why: g.short, From: "derived"})
		}
	}
	for _, h := range m.Holds {
		switch h.Kind {
		case "park":
			out = append(out, Attempt{Boss: strings.TrimPrefix(h.Key, "park:"), Class: attempt.Behaviour, Cause: attempt.NeverStarted, Detail: "park", Why: h.Detail, From: "derived"})
		case "hold":
			out = append(out, Attempt{Boss: h.Key, Class: attempt.Behaviour, Cause: attempt.NeverStarted, Detail: "hold", Why: h.Detail, From: "derived"})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		return a.Detail+a.Boss < b.Detail+b.Boss
	})
	return out
}

// LevelerKills lists the bosses killed by the leveler's plain clear (a `combat kill` boss line with path=leveler), with counts.
func (m *Model) LevelerKills() map[string]int {
	out := map[string]int{}
	for b, p := range m.pathKills {
		if n := p[attempt.PathLeveler]; n > 0 {
			out[b] = n
		}
	}
	return out
}

func label(a Attempt) string {
	s := a.Class
	for _, x := range []string{a.Cause, a.Detail} {
		if x != "" {
			s += "/" + x
		}
	}
	return s
}

// RenderAttempts prints the attempt summary of `d2why -attempts`: counts per class and cause, the list, the standing
// never-started reasons and the leveler kills.
func (m *Model) RenderAttempts(w io.Writer) {
	m.Finish()
	src := "none"
	if len(m.Attempts) > 0 {
		src = m.Attempts[0].From
	}
	fmt.Fprintf(w, "BOSS ATTEMPTS (%d, from %s)\n", len(m.Attempts), src)
	n := map[string]int{}
	by := map[string]int{}
	for _, a := range m.Attempts {
		n[a.Class]++
		by[label(a)]++
	}
	fmt.Fprintf(w, "  classes: kill %d, behaviour %d, power %d, void %d\n", n[attempt.Kill], n[attempt.Behaviour], n[attempt.Power], n[attempt.Void])
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "  %-34s %d\n", k, by[k])
	}
	for _, a := range m.Attempts {
		fmt.Fprintf(w, "  %s  %-12s path=%-7s %s", clock(a.T, m.First), a.Boss, a.Path, label(a))
		if a.Why != "" {
			fmt.Fprintf(w, "  (%s)", trunc(a.Why, 90))
		}
		fmt.Fprintln(w)
	}
	if ns := m.NeverStarted(); len(ns) > 0 {
		fmt.Fprintln(w, "  never started, standing at the end of the log:")
		for _, a := range ns {
			fmt.Fprintf(w, "    %-34s %s: %s\n", label(a), a.Boss, trunc(a.Why, 90))
		}
	}
	lk := m.LevelerKills()
	names := make([]string, 0, len(lk))
	for b := range lk {
		names = append(names, b)
	}
	sort.Strings(names)
	for _, b := range names {
		fmt.Fprintf(w, "  LEVELER-KILL: %s killed %d time(s) by the leveler's plain clear (path=leveler): labelled, never counts for official or gate results\n", b, lk[b])
	}
	if m.Stalls > 0 {
		fmt.Fprintf(w, "  stall events: %d (a running board run with no status change and no kill)\n", m.Stalls)
	}
	if m.Degraded() {
		fmt.Fprintln(w, "  degraded log (no journal lines): classes are derived from boss run lines; stalls and attempt events were not recorded")
	}
}
