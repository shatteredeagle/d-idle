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
	case 17, 18:
		return []int{0, 1, 2, 3, 4}
	case 22:
		return []int{1, 2, 3}
	case 23:
		return []int{1, 2}
	}
	return []int{0}
}

// TestStatLinesSweepReal words every itemstatcost row that has a description with representative values and params and
// checks the output never shows a printf verb, a doubled sign or the fallback line (S: needs the real install at realInstall).
func TestStatLinesSweepReal(t *testing.T) {
	db := realDB(t)
	checked := 0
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
						if (s.DescFunc == 17 || s.DescFunc == 18) && p > 3 {
							continue // no period tag for a param the game never writes
						}
						t.Errorf("%s fn=%d param=%d value=%d: fallback %q", s.Name, s.DescFunc, p, val, l)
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
	t.Logf("%d lines checked", checked)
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

// TestStatLinesTimeOfDayReal pins by-time-of-day lines against the real strings (param 0 = of Sunlight, 3 = of Dawn in the
// real tables; 1 and 2 are U).
func TestStatLinesTimeOfDayReal(t *testing.T) {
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
	for _, c := range []struct {
		stat       string
		param, val int
		want       string
	}{
		{"item_armor_bytime", 0, 20, "+20 Defense (Increases During Daytime)"},
		{"item_armor_bytime", 3, 10, "+10 Defense (Increases Near Dawn)"},
		{"item_hp_bytime", 1, 5, "+5 to Life (Increases Near Dusk)"},
		{"item_strength_bytime", 2, 3, "+3 to Strength (Increases During Nighttime)"},
		{"item_resist_fire_bytime", 0, 7, "Fire Resist +7% (Increases During Daytime)"},
	} {
		got := db.StatLines(fmt.Sprintf("%d:%d:%d", id(c.stat), c.param, c.val))
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s param %d: got %q want [%q]", c.stat, c.param, got, c.want)
		}
	}
}

// TestStatLinesDroppableReal words every stat reachable from a unique, set item, runeword or spawnable affix through
// properties.txt and fails when one still falls to the "Unknown property" line (S: needs the real install). Rows whose property
// starts with "*" are commented out in the tables and ignored by the game.
func TestStatLinesDroppableReal(t *testing.T) {
	db := realDB(t)
	props := map[string]*Property{}
	for _, p := range db.Properties {
		props[strings.ToLower(p.Code)] = p
	}
	seen := map[string]bool{}
	use := func(src string, ps []Prop) {
		for _, pr := range ps {
			code := strings.ToLower(pr.Code)
			if strings.HasPrefix(code, "*") {
				continue
			}
			p := props[code]
			if p == nil {
				t.Errorf("%s: property %q is not in properties.txt", src, pr.Code)
				continue
			}
			for _, sl := range p.Slots {
				if sl.Stat == "" || seen[sl.Stat] {
					continue
				}
				seen[sl.Stat] = true
				var st *StatCost
				for _, s := range db.StatCosts {
					if s.Name == sl.Stat {
						st = s
					}
				}
				if st == nil || st.DescFunc == 0 {
					continue
				}
				for _, par := range sweepParams(st.DescFunc) {
					val := 5
					if st.DescFunc == 24 {
						val = 5 + 256*8
					}
					for _, l := range db.StatLines(fmt.Sprintf("%d:%d:%d", st.ID, par, val)) {
						if strings.Contains(l, "Unknown property") && !((st.DescFunc == 17 || st.DescFunc == 18) && par > 3) {
							t.Errorf("%s (%s) stat %s param %d: %q", src, pr.Code, sl.Stat, par, l)
						}
					}
				}
			}
		}
	}
	for _, u := range db.Uniques {
		use("unique "+u.Name, u.Props)
	}
	for _, u := range db.SetItems {
		use("set item "+u.Name, u.Props)
	}
	for _, r := range db.Runewords {
		use("runeword "+r.Name, r.Props)
	}
	for _, a := range append(append([]*Affix{}, db.Prefixes...), db.Suffixes...) {
		if a.Spawnable {
			use("affix "+a.Display, a.Mods)
		}
	}
	t.Logf("%d distinct stats reached", len(seen))
}
