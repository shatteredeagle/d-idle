package scenario

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// A long run: many kill lines by one skill first, then a few by a skill learned later. Before the per-pattern cap the
// first pattern filled the one cap of maxLogLines and the later skill read RED (card demo-harness). Two classes.
func TestLogLineCapIsPerPattern(t *testing.T) {
	for _, tc := range []struct{ class, early, late string }{{"Paladin", "Attack", "Zeal"}, {"Sorceress", "Fire Bolt", "Frozen Orb"}} {
		var b strings.Builder
		t0 := time.Date(2026, 11, 29, 3, 0, 0, 0, time.UTC)
		n := 0
		line := func(msg, skill string) {
			fmt.Fprintf(&b, `{"time":%q,"level":"INFO","msg":%q,"last_skill":%q}`+"\n", t0.Add(time.Duration(n)*time.Second).Format(time.RFC3339Nano), msg, skill)
			n++
		}
		for range maxLogLines + 200 {
			line("combat kill", tc.early)
		}
		for range 3 {
			line("combat kill", tc.late)
		}
		as := []Assert{
			{Kind: ALogLine, Pattern: `^combat kill .*\blast_skill=` + tc.early + `\b`},
			{Kind: ALogLine, Pattern: `^combat kill .*\blast_skill=` + tc.late + `\b`, Min: 3, Max: ip(3)},
			{Kind: ALogLine, Pattern: `^combat kill `, Min: 1}, // overlaps both: a kept line counts for every pattern it matches
		}
		lines, ok := CollectLog(as, []byte(b.String()), 60)
		if !ok {
			t.Fatal("log not read")
		}
		if len(lines) > len(as)*maxLogLines {
			t.Errorf("%s kept %d lines, over the per-pattern bound", tc.class, len(lines))
		}
		rs := Evaluate(as, State{Class: tc.class, Has: []string{"log"}, LogLines: lines})
		for i, r := range rs {
			if !r.OK || r.Unobserved {
				t.Errorf("%s assert %d: %+v", tc.class, i, r)
			}
		}
	}
}
