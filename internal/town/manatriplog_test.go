package town_test

import (
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// manatriplog: every potion visit that wanted or bought mana logs one "mana trip: bought N (belt M)" line with pack, gold and clvl.
func TestManaTripLogLine(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		clvl  int
	}{{d2.Sorceress, 6}, {d2.Barbarian, 6}, {d2.Barbarian, 5}} {
		class := tc.class
		rep, log := restockVisit(t, class, 500, tc.clvl)
		var line string
		for _, l := range strings.Split(log, "\n") {
			if strings.Contains(l, "mana trip: bought") {
				line = l
			}
		}
		if tc.clvl < 6 { // Barbarian below manaFromClvl: need 0, the visit wanted no mana, so it is no mana trip (manatrip2)
			if line != "" {
				t.Errorf("barbarian logged a mana trip: %q", line)
			}
			continue
		}
		if line == "" {
			t.Fatalf("%v: no mana trip line in %q", class, log)
		}
		for _, f := range []string{"pack=", "gold=", "clvl=" + strconv.Itoa(tc.clvl)} {
			if !strings.Contains(line, f) {
				t.Errorf("%v: line %q lacks %s", class, line, f)
			}
		}
		if n := boughtLike(rep, "Mana"); !strings.Contains(line, "bought "+strconv.Itoa(n)+" ") {
			t.Errorf("%v: line %q, bought %d mana potions", class, line, n)
		}
	}
}
