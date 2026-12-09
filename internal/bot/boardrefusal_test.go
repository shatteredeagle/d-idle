package bot

import "testing"

func TestTransientRefusal(t *testing.T) {
	cases := []struct {
		why, code string
		ok        bool
	}{
		{"refused (route_closed): area not allowed now: Outer Cloister (27): route guard (1 healing potions < 2)", "needs_potions", true},
		{"area not allowed now: Cold Plains (3): route guard (clvl 12 < 20)", "route_closed", true},
		{"area not allowed now: Cold Plains (3): route guard (0 mana potions < 2 (caster))", "needs_potions", true},
		{"nav: no exit to that level: level 28 from 27", "", false},
		{"npc not found", "", false},
		{"died on the way", "", false},
	}
	for _, c := range cases {
		code, words, ok := transientRefusal(c.why)
		if ok != c.ok || code != c.code || ok && words == "" {
			t.Errorf("%q: got %q %q %v", c.why, code, words, ok)
		}
	}
	if _, w, _ := transientRefusal(cases[0].why); w != "needs 2 healing potions (have 1); the hero restocks at the next town visit" {
		t.Errorf("words: %q", w)
	}
}
