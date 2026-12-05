// Package tracedetect reads a bot log after a run and flags waste and trouble: potions drunk for nothing, a boss that
// was not attacked, casts that did nothing, loot left behind, where the time went, nested fights and late scheduler
// ticks, and time pinned without a swing. Ideas from the prior-art trace tool (docs/research/priorart), no code.
// Log only: nothing here touches the game or the bot.
package tracedetect

import (
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/journal"
)

// Event is one parsed log line, JSON or text slog.
type Event struct {
	T   time.Time // game time (vtMs) when the line has it, else the wall time
	Msg string
	KV  map[string]string
}

// Int returns a numeric field, 0 when absent.
func (e Event) Int(k string) int {
	n, _ := strconv.Atoi(e.KV[k])
	return n
}

// Float returns a numeric field, 0 when absent.
func (e Event) Float(k string) float64 {
	f, _ := strconv.ParseFloat(e.KV[k], 64)
	return f
}

// ParseLine reads a JSON or text (time=... level=... msg=... k=v) log line; ok is false for anything else.
func ParseLine(b []byte) (Event, bool) {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return Event{}, false
	}
	if s[0] == '{' {
		l, ok := journal.Parse([]byte(s))
		if !ok {
			return Event{}, false
		}
		t := l.Wall
		if l.VT > 0 {
			t = time.UnixMilli(l.VT)
		}
		return Event{T: t, Msg: l.Msg, KV: l.KV}, true
	}
	kv := parseText(s)
	msg, ok := kv["msg"]
	if !ok {
		return Event{}, false
	}
	delete(kv, "msg")
	var t time.Time
	if w, err := time.Parse(time.RFC3339Nano, kv["time"]); err == nil {
		t = w
	}
	if n, err := strconv.ParseInt(kv["vtMs"], 10, 64); err == nil && n > 0 {
		t = time.UnixMilli(n)
	}
	delete(kv, "time")
	delete(kv, "level")
	return Event{T: t, Msg: msg, KV: kv}, true
}

// parseText splits a logfmt line into key/value pairs; values may be double quoted with backslash escapes.
func parseText(s string) map[string]string {
	kv := map[string]string{}
	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		j := i
		for j < len(s) && s[j] != '=' && s[j] != ' ' {
			j++
		}
		if j >= len(s) || s[j] != '=' {
			break
		}
		key := s[i:j]
		i = j + 1
		var val string
		if i < len(s) && s[i] == '"' {
			i++
			var sb strings.Builder
			for i < len(s) && s[i] != '"' {
				if s[i] == '\\' && i+1 < len(s) {
					i++
				}
				sb.WriteByte(s[i])
				i++
			}
			i++
			val = sb.String()
		} else {
			j = i
			for j < len(s) && s[j] != ' ' {
				j++
			}
			val, i = s[i:j], j
		}
		kv[key] = val
	}
	return kv
}
