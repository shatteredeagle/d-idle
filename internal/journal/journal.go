// Package journal is the decision journal schema (docs/journal.md) and its reducer. The bot writes `journal` log lines at
// four kinds of change (a new decision, a refusal change, a board run status change, an auto-start hold change); Reduce
// folds those lines, and in a degraded mode the older act gate, park and split lines, into a Model that cmd/d2why prints.
// Log only: nothing here changes what the hero does.
package journal

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Msg is the log message of every journal line; the field "ev" tells which event it is.
const Msg = "journal"

// Events of the journal (field "ev").
const (
	EvDecision = "decision" // a new decision-ring entry: code, family, area, held, p.<param>
	EvRefusal  = "refusal"  // a standing refusal: act=set|change|clear, what, need, code, wake, count
	EvRun      = "run"      // a board run status change: quest, chunk, from, to, code
	EvHold     = "hold"     // the board's auto-start hold changed: code ("" = cleared), why
	EvAttempt  = "attempt"  // a boss run ended: boss, path, class, cause, detail, killed, why (internal/attempt)
	EvStall    = "stall"    // a running board run showed no progress for StallMinutes: quest, chunk, mins
)

// Acts of a refusal line.
const (
	ActSet    = "set"
	ActChange = "change"
	ActClear  = "clear"
)

// KV builds the key/value list of one journal line. Params become p.<key> in sorted order so lines are stable.
func KV(ev string, kv ...any) []any { return append([]any{"ev", ev}, kv...) }

// ParamKV flattens a params map into p.<key> pairs, sorted.
func ParamKV(params map[string]string) []any {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]any, 0, 2*len(keys))
	for _, k := range keys {
		out = append(out, "p."+k, params[k])
	}
	return out
}

// Line is one parsed log line. T is the game-time stamp (vtMs when the line has it, else the last seen vtMs, else the
// wall time of the line), so lockstep and real-time runs share one base. VT is 0 when T came from elsewhere.
type Line struct {
	T     time.Time
	Wall  time.Time
	VT    int64
	Level string
	Msg   string
	KV    map[string]string
}

// Get returns a field, "" when absent.
func (l Line) Get(k string) string { return l.KV[k] }

// Int returns a numeric field, 0 when absent or not a number.
func (l Line) Int(k string) int {
	n, _ := strconv.Atoi(l.KV[k])
	return n
}

// Parse reads one JSON log line (the bot's slog JSON). ok is false for blank or non-JSON lines.
func Parse(b []byte) (Line, bool) {
	b = []byte(strings.TrimSpace(string(b)))
	if len(b) == 0 || b[0] != '{' {
		return Line{}, false
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.UseNumber()
	var raw map[string]any
	if dec.Decode(&raw) != nil {
		return Line{}, false
	}
	l := Line{KV: map[string]string{}}
	for k, v := range raw {
		switch x := v.(type) {
		case string:
			l.KV[k] = x
		case json.Number:
			l.KV[k] = x.String()
		case bool:
			l.KV[k] = strconv.FormatBool(x)
		case nil:
		default:
			c, _ := json.Marshal(x)
			l.KV[k] = string(c)
		}
	}
	l.Msg, l.Level = l.KV["msg"], l.KV["level"]
	delete(l.KV, "msg")
	delete(l.KV, "level")
	if t, err := time.Parse(time.RFC3339Nano, l.KV["time"]); err == nil {
		l.Wall = t
	}
	delete(l.KV, "time")
	if n, err := strconv.ParseInt(l.KV["vtMs"], 10, 64); err == nil && n > 0 {
		l.VT = n
	}
	if l.Msg == "" {
		return Line{}, false
	}
	return l, true
}
