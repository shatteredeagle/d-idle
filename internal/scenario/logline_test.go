package scenario

import (
	"encoding/json"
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

func TestLogLineExplicitMinZero(t *testing.T) {
	var as []Assert
	if err := json.Unmarshal([]byte(`[{"kind":"log_line","pattern":"^fight","min":0,"max":1},{"kind":"log_line","pattern":"^fight","max":1},{"kind":"log_line","pattern":"^fight","max":0}]`), &as); err != nil {
		t.Fatal(err)
	}
	if !as[0].MinSet || as[1].MinSet || as[2].MinSet {
		t.Fatalf("MinSet %v %v %v", as[0].MinSet, as[1].MinSet, as[2].MinSet)
	}
	b, _ := json.Marshal(as[0])
	if !strings.Contains(string(b), `"min":0`) {
		t.Errorf("round trip lost min 0: %s", b)
	}
	// want: explicit min 0 (max 1), missing min (max 1), missing min with max 0
	cases := []struct {
		n    int
		want [3]bool
	}{{0, [3]bool{true, false, true}}, {1, [3]bool{true, true, false}}, {2, [3]bool{false, false, false}}}
	for _, class := range []string{"Paladin", "Barbarian"} {
		for _, c := range cases {
			var lines []LogLine
			for i := 0; i < c.n; i++ {
				lines = append(lines, LogLine{T: 1, Text: "fight start"})
			}
			rs := Evaluate(as, State{Class: class, Has: []string{"log"}, LogLines: lines})
			for i, r := range rs {
				if r.OK != c.want[i] {
					t.Errorf("%s n=%d assert %d: OK %v want %v", class, c.n, i, r.OK, c.want[i])
				}
			}
		}
	}
}
