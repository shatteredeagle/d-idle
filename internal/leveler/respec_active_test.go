package leveler

import (
	"errors"
	"testing"
)

func activeTarget(t *testing.T, class string) *Build {
	t.Helper()
	to, err := ParseBuild([]byte(`{"build":"tgt","class":"` + class + `","combat":"x","rows":[
	 {"clvl":3,"skills":[{"skill":"B","points":1}]},
	 {"clvl":4,"vitality":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	return to
}

// Two builds: the one with a respec step moves to the target once activeTable names it; the one without a step is
// untouched, with or without an (empty) activeTable.
func TestResolveActiveTwoBuilds(t *testing.T) {
	withStep := srcBuild(t, true) // sorceress, step to "tgt"
	without, err := ParseBuild(buildJSON("paladin", "plain", ""))
	if err != nil {
		t.Fatal(err)
	}
	loads := map[string]*Build{"tgt": activeTarget(t, "sorceress"), "ptgt": activeTarget(t, "paladin")}
	load := func(n string) (*Build, error) {
		if b := loads[n]; b != nil {
			return b, nil
		}
		return nil, errors.New("not loaded " + n)
	}

	for _, b := range []*Build{withStep, without} {
		if got, err := ResolveActive(b, "", b.Class, load); err != nil || got != b {
			t.Errorf("%s: empty active changed the table: %v %v", b.Name, got, err)
		}
	}
	got, err := ResolveActive(withStep, "tgt", "Sorceress", load)
	if err != nil {
		t.Fatal(err)
	}
	if got == withStep || len(got.Rows) != 2 || got.Rows[0].Clvl != 3 || got.Rows[0].Attr != [numAttr]int{4, 0, 6, 0} {
		t.Fatalf("not resolved through After: %+v", got.Rows)
	}
	if len(withStep.Rows) != 2 || len(withStep.RespecSteps) != 1 {
		t.Error("the source table was changed")
	}
	// the build without a step never silently keeps its own table for a foreign activeTable
	if _, err := ResolveActive(without, "ptgt", "paladin", load); !errors.Is(err, ErrRespecBad) {
		t.Errorf("no step to ptgt: %v", err)
	}
	if _, err := ResolveActive(withStep, "tgt", "paladin", load); !errors.Is(err, ErrWrongClass) {
		t.Errorf("wrong class: %v", err)
	}
	if _, err := ResolveActive(withStep, "tgt", "sorceress", func(string) (*Build, error) { return nil, errors.New("gone") }); err == nil {
		t.Error("load error swallowed")
	}
	if _, err := ResolveActive(nil, "tgt", "sorceress", load); !errors.Is(err, ErrRespecBad) {
		t.Errorf("nil source: %v", err)
	}
}
