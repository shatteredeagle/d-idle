package splits

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func logOf(minutes int, ss ...Split) string {
	var b strings.Builder
	for i := 0; i < minutes; i++ {
		b.WriteString(`{"msg":"minute"}` + "\n")
	}
	for _, s := range ss {
		fmt.Fprintf(&b, `{"msg":"split","id":%q,"diff":0,"min":%d,"dmin":%d,"clvl":%d,"kills":%d,"dkills":%d,"ddeaths":%d,"potionsUsed":%d,"gold":%d,"restarts":%d,"pre":false}`+"\n", s.ID, s.Min, s.DMin, s.Clvl, s.Kills, s.DKills, s.DDeaths, s.Potions, s.Gold, s.Restarts)
	}
	return b.String()
}

func sp(id string, min, dmin, clvl int) Split {
	s := Split{ID: id, DMin: dmin, DDeaths: 1}
	s.Min, s.Clvl = min, clvl
	return s
}

func run(t *testing.T, seed int64, label string, ss ...Split) Run {
	l, err := ParseLog(strings.NewReader(logOf(100, ss...)), 0)
	if err != nil {
		t.Fatal(err)
	}
	return Run{Seed: seed, Label: label, Log: l}
}

func TestMedianBaselineSkippedCheated(t *testing.T) {
	tb, _ := Default()
	mk := func(seed int64, label string, off int) Run {
		return run(t, seed, label, sp("den", 10+off, 10+off, 5), sp("smith", 60+off, 50, 9))
	}
	base := Set{"base", []Run{mk(1, "EARNED", 0), mk(2, "EARNED", 10), mk(3, "EARNED", 20)}}
	test := Set{"test", []Run{mk(1, "CHEATED", -5), mk(2, "EARNED", -5)}}
	var buf bytes.Buffer
	Render(&buf, tb, []Set{base, test}, 0)
	out := buf.String()
	for _, want := range []string{"label EARNED", "mixed, CHEATED 1/2", "[baseline]", "-15"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	// countess is optional and smith (later) was reached: skipped; cain is not optional: plain "-"
	if !strings.Contains(out, "skipped (3/3)") || !strings.Contains(out, "0/3    -") {
		t.Errorf("skipped handling:\n%s", out)
	}
}

func TestLabelOf(t *testing.T) {
	for in, want := range map[string]string{"CHEATED": "CHEATED", "EARNED": "EARNED", "gear_tier=x": "SETUP-EQUIPPED", "": "unlabelled"} {
		if got := LabelOf([]string{in}); got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
	if LabelOf([]string{"EARNED", "CHEATED"}) != "CHEATED" {
		t.Error("CHEATED must win")
	}
}
