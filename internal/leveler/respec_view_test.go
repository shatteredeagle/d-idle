package leveler

import (
	"errors"
	"strings"
	"testing"
)

func viewPair(t *testing.T, class string) (*Build, func(string) (*Build, error)) {
	t.Helper()
	src, err := ParseBuild(buildJSON(class, "src", goodStep))
	if err != nil {
		t.Fatal(err)
	}
	tgt, err := ParseBuild(buildJSON(class, "tgt", ""))
	if err != nil {
		t.Fatal(err)
	}
	tgt.Rows = append(tgt.Rows, Row{Clvl: 4, Skills: []SkillPts{{Skill: "B", Points: 1}}})
	return src, func(n string) (*Build, error) {
		if n != "tgt" {
			return nil, errors.New("no table " + n)
		}
		return tgt, nil
	}
}

func TestRespecNotes(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		src, _ := viewPair(t, class)
		n := RespecNotes(src)
		if len(n) != 1 || !strings.Contains(n[0], "clvl 3") || !strings.Contains(n[0], "target tgt") || !strings.Contains(n[0], "normal") {
			t.Errorf("%s: notes %q", class, n)
		}
		src.RespecSteps[0].Enabled = false
		if n := RespecNotes(src); len(n) != 0 {
			t.Errorf("%s: disabled step noted: %q", class, n)
		}
	}
}

func TestRespecAskText(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		src, _ := viewPair(t, class)
		d := src.NextRespec(RespecState{Clvl: 3, Difficulty: "normal", TokenOpen: true})
		if !d.Ask || d.Due == nil {
			t.Fatalf("%s: decision %+v", class, d)
		}
		title, detail := RespecAskText(*d.Due, false, true)
		if !strings.Contains(title, "clvl 3") || !strings.Contains(detail, "not locked yet") || strings.Contains(detail, "Auto-spend is off") || !strings.Contains(detail, "tgt") {
			t.Errorf("%s: %q / %q", class, title, detail)
		}
		_, both := RespecAskText(*d.Due, false, false)
		if !strings.Contains(both, "not locked yet and Auto-spend is off") {
			t.Errorf("%s: both: %q", class, both)
		}
		if _, off := RespecAskText(*d.Due, true, false); strings.Contains(off, "not locked") || !strings.Contains(off, "Auto-spend is off") {
			t.Errorf("%s: off: %q", class, off)
		}
	}
}
