package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"time"
)

// LogLine is one bot log line kept for a log_line assertion: Text is `<msg> k=v ...` (attributes sorted), T the line's
// place in the run in virtual minutes.
type LogLine struct {
	T    float64 `json:"t"`
	Text string  `json:"text"`
}

// maxLogLines caps what one run keeps per log_line pattern (a pattern that matches every line must not bloat the result file).
const maxLogLines = 500

func (a Assert) validateLogLine() error {
	if a.Pattern == "" {
		return fmt.Errorf("log_line needs pattern")
	}
	if _, err := regexp.Compile(a.Pattern); err != nil {
		return fmt.Errorf("log_line pattern: %w", err)
	}
	if a.Min < 0 || a.Max != nil && *a.Max < a.Min {
		return fmt.Errorf("log_line min %d max bounds", a.Min)
	}
	if a.FromMin < 0 || a.ToMin < 0 || a.ToMin != 0 && a.ToMin <= a.FromMin {
		return fmt.Errorf("log_line window %v to %v", a.FromMin, a.ToMin)
	}
	return nil
}

// CollectLog reads the bot's JSON log (one object per line) and returns the lines that match any log_line pattern of as.
// The virtual minute of a line is its wall-clock share of the log's span times virtualMin: a LINEAR MAPPING (U: lockstep
// does not pace the wall clock evenly, so a window is a coarse bound, not an exact time). ok is false when no line of the
// log parses as a bot log line (a log that is not the bot's): the fact is then not observed.
func CollectLog(as []Assert, log []byte, virtualMin float64) (lines []LogLine, ok bool) {
	var res []*regexp.Regexp
	for _, a := range as {
		if a.Kind == ALogLine || a.Kind == ABossKilled {
			if re, err := regexp.Compile(a.logPattern()); err == nil {
				res = append(res, re)
			}
		}
	}
	type rec struct {
		t    time.Time
		text string
	}
	var all []rec
	for _, l := range bytes.Split(log, []byte("\n")) {
		if len(l) == 0 || l[0] != '{' {
			continue
		}
		var m map[string]any
		if json.Unmarshal(l, &m) != nil {
			continue
		}
		msg, _ := m["msg"].(string)
		ts, _ := m["time"].(string)
		t, err := time.Parse(time.RFC3339Nano, ts)
		if msg == "" || err != nil {
			continue
		}
		var keys []string
		for k := range m {
			if k != "msg" && k != "time" && k != "level" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		text := msg
		for _, k := range keys {
			text += fmt.Sprintf(" %s=%v", k, m[k])
		}
		all = append(all, rec{t, text})
	}
	if len(all) == 0 {
		return nil, false
	}
	t0, t1 := all[0].t, all[len(all)-1].t
	// The cap is per pattern (card demo-harness): with one cap for all patterns a frequent line (every kill of a long
	// run) filled it in the first virtual minutes and a rare later line (a skill learned at clvl 12) was never kept, so
	// its assertion read RED on a run that had it.
	kept := make([]int, len(res))
	for _, r := range all {
		keep := false
		for i, re := range res {
			if kept[i] < maxLogLines && re.MatchString(r.text) {
				kept[i]++
				keep = true
			}
		}
		if !keep {
			continue
		}
		v := 0.0
		if span := t1.Sub(t0); span > 0 {
			v = float64(r.t.Sub(t0)) / float64(span) * virtualMin
		}
		lines = append(lines, LogLine{T: v, Text: r.text})
	}
	return lines, true
}

func evalLogLine(a Assert, st State) AssertResult {
	lo := a.Min
	if lo == 0 && !a.MinSet && (a.Max == nil || *a.Max > 0) {
		lo = 1 // min unset means one line (an explicit min 0 allows none); absence is written max 0
	}
	want := fmt.Sprintf("log lines /%s/ >= %d", a.Pattern, lo)
	if a.Max != nil {
		want += fmt.Sprintf(" and <= %d", *a.Max)
	}
	if a.FromMin > 0 || a.ToMin > 0 {
		want += fmt.Sprintf(" in virtual min %g..%g", a.FromMin, a.ToMin)
	}
	if !st.has("log") {
		return unobs(want, "the bot log")
	}
	re := regexp.MustCompile(a.Pattern) // validated at load
	n, first := 0, ""
	for _, l := range st.LogLines {
		if l.T < a.FromMin || a.ToMin > 0 && l.T > a.ToMin || !re.MatchString(l.Text) {
			continue
		}
		if n == 0 {
			first = l.Text
		}
		n++
	}
	got := fmt.Sprintf("%d lines", n)
	if first != "" {
		if len(first) > 160 {
			first = first[:160] + "..."
		}
		got += ", first: " + first
	}
	return AssertResult{OK: n >= lo && (a.Max == nil || n <= *a.Max), Want: want, Got: got}
}

// logPattern is the regexp a log assertion matches: the pattern itself, or for boss_killed the kill line of that monster.
// V: the combat module logs `combat kill` with monster=<name> (internal/combat/fight.go); the boss flag is not used because
// whether d2d marks Andariel as a boss is U. The observer's `killtime` line (internal/bot/observe.go) counts too: it
// follows the monster table, so it also sees a boss that dies to the minions after the hero's fight loop has ended
// (V necrosolid seed 6500: boss run killed:true, quest done, loot picked, no `combat kill` line).
func (a Assert) logPattern() string {
	if a.Kind == ABossKilled {
		return `(?i)^(?:combat kill|killtime) .*\bmonster=` + regexp.QuoteMeta(a.Code) + `\b`
	}
	return a.Pattern
}

func evalBossKilled(a Assert, st State) AssertResult {
	la := Assert{Kind: ALogLine, Pattern: a.logPattern(), FromMin: a.FromMin, ToMin: a.ToMin, Min: 1}
	r := evalLogLine(la, st)
	r.Want = "boss killed: " + a.Code
	if a.FromMin > 0 || a.ToMin > 0 {
		r.Want += fmt.Sprintf(" in virtual min %g..%g", a.FromMin, a.ToMin)
	}
	return r
}
