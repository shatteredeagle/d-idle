package data

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

var (
	leftoverVerb = regexp.MustCompile(`%[+]?[disx]`)
	doubledSign  = regexp.MustCompile(`[+-]\d+%? [+-]\d|[+-][+-]\d`)
)

// sweepParams are the params tried per descfunc: the ones the function reads (class, tab, skill, level, monster type).
func sweepParams(fn int) []int {
	switch fn {
	case 13:
		return []int{0, 1, 2, 3, 4, 5, 6}
	case 14:
		return []int{0, 1, 2, 8, 9, 10, 40, 41, 42, 48, 49, 50}
	case 15, 24:
		return []int{36<<6 | 5, 54<<6 | 1, 0}
	case 16, 27, 28:
		return []int{36, 54, 143, 220}
	case 22:
		return []int{1, 2, 3}
	case 23:
		return []int{1, 2}
	}
	return []int{0}
}

// timeOfDay: descfuncs 17 and 18 are the by-time-of-day stats. The game words them from a day/night state a stored item does
// not carry (no string holds the tag, U), so they legitimately keep the "Unknown property" line rather than a guessed wording.
func timeOfDay(fn int) bool { return fn == 17 || fn == 18 }

// TestStatLinesSweepReal words every itemstatcost row that has a description with representative values and params and
// checks the output never shows a printf verb, a doubled sign or the fallback line (S: needs the real install at realInstall).
func TestStatLinesSweepReal(t *testing.T) {
	db := realDB(t)
	checked := 0
	var noWording []string
	for _, s := range db.StatCosts {
		if s.DescFunc == 0 {
			continue
		}
		for _, p := range sweepParams(s.DescFunc) {
			for _, v := range []int{1, 5, 25} {
				val := v
				if s.DescFunc == 24 {
					val = v + 256*(v+3)
				}
				lines := db.StatLines(fmt.Sprintf("%d:%d:%d", s.ID, p, val))
				if len(lines) == 0 {
					t.Errorf("%s fn=%d param=%d value=%d: no line", s.Name, s.DescFunc, p, val)
				}
				for _, l := range lines {
					checked++
					switch {
					case strings.Contains(l, "Unknown property"):
						if !timeOfDay(s.DescFunc) {
							t.Errorf("%s fn=%d param=%d value=%d: fallback %q", s.Name, s.DescFunc, p, val, l)
						} else if p == 0 && v == 1 {
							noWording = append(noWording, s.Name)
						}
					case leftoverVerb.MatchString(l):
						t.Errorf("%s fn=%d param=%d value=%d: leftover verb %q", s.Name, s.DescFunc, p, val, l)
					case doubledSign.MatchString(l):
						t.Errorf("%s fn=%d param=%d value=%d: doubled sign %q", s.Name, s.DescFunc, p, val, l)
					case strings.Contains(l, "%!"):
						t.Errorf("%s: format error %q", s.Name, l)
					}
				}
			}
		}
	}
	t.Logf("%d lines checked; by-time-of-day stats without a wording: %d", checked, len(noWording))
}

// TestStatLinesReportedReal pins the three owner screenshots (2026-12-09) against the real strings.
func TestStatLinesReportedReal(t *testing.T) {
	db := realDB(t)
	id := func(name string) int {
		for _, s := range db.StatCosts {
			if s.Name == name {
				return s.ID
			}
		}
		t.Fatalf("no stat %s", name)
		return 0
	}
	for _, c := range []struct{ props, want string }{
		{fmt.Sprintf("%d:0:3;%d:0:3;%d:0:3;%d:0:3", id("fireresist"), id("lightresist"), id("coldresist"), id("poisonresist")), "All Resistances +3"},
		{fmt.Sprintf("%d:0:3", id("item_replenish_durability")), "Repairs 1 durability in 34 seconds"},
		{fmt.Sprintf("%d:36:1;%d:36:1", id("item_singleskill"), id("item_singleskill")), "+1 to Fire Bolt (Sorceress Only)"},
	} {
		got := db.StatLines(c.props)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: got %q want [%q]", c.props, got, c.want)
		}
	}
}
