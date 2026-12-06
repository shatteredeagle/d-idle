package decide

import (
	"sort"
	"testing"
)

// Owner decision 2026-12-05 (review 4.2 rule 1): policy rows are additive, never multiplicative. No two rows set the
// same knob or carry rules for the same decision point, so an option can be proven alone against the default and the
// cost is the sum of the options, not their product. Overlaps that exist today are named here as known; a new one
// fails. The test changes no behaviour and no data.
var knownKnobOverlaps = map[string][]string{}

var knownPointOverlaps = map[string][]string{}

func TestPolicyRowsShareNoKnobAndNoPoint(t *testing.T) {
	cat := mustCat(t)
	pt, err := ShippedPolicy(cat)
	if err != nil {
		t.Fatal(err)
	}
	knob := map[string]map[string]bool{}
	point := map[string]map[string]bool{}
	add := func(m map[string]map[string]bool, key, row string) {
		if m[key] == nil {
			m[key] = map[string]bool{}
		}
		m[key][row] = true
	}
	product, visible, unlocked := 1.0, 0, 1.0
	for _, r := range pt.Rows {
		vis, free := 0, 0
		for _, o := range r.Options {
			for k := range o.Knobs {
				add(knob, k, r.ID)
			}
			for _, ck := range o.ClassKnobs {
				for k := range ck {
					add(knob, k, r.ID)
				}
			}
			for _, ru := range o.Rules {
				add(point, ru.Point, r.ID)
			}
			if !o.Hidden {
				vis++
				if o.Unlock == "" {
					free++
				}
			}
		}
		visible += vis
		product *= float64(vis)
		unlocked *= float64(free)
	}
	t.Logf("rows %d, visible options %d, product %.0f, without unlock-gated options %.0f", len(pt.Rows), visible, product, unlocked)
	for _, c := range []struct {
		what  string
		m     map[string]map[string]bool
		known map[string][]string
	}{{"knob", knob, knownKnobOverlaps}, {"decision point", point, knownPointOverlaps}} {
		for key, rows := range c.m {
			if len(rows) < 2 {
				continue
			}
			var names []string
			for r := range rows {
				names = append(names, r)
			}
			sort.Strings(names)
			want := c.known[key]
			if len(want) != len(names) {
				t.Errorf("%s %q is set by rows %v: rows must not share one (list it as known only with the owner's say)", c.what, key, names)
				continue
			}
			for i := range names {
				if names[i] != want[i] {
					t.Errorf("%s %q: rows %v differ from the known list %v", c.what, key, names, want)
					break
				}
			}
		}
	}
}
