package boss

import "testing"

// The drink line of a fight: the knob (Opts.DrinkPct, boss.drinkPct) wins over the encounter row (drinkPct), which wins
// over the script's own number (today's 50 for Andariel). Checked for a melee and a caster row.
func TestDrinkLine(t *testing.T) {
	s := &Script{DrinkPct: 50}
	for _, c := range []struct {
		name string
		enc  *Encounter
		knob int
		want int
	}{
		{"paladin default", &Encounter{Boss: NameAndariel, Class: "paladin"}, 0, 50},
		{"sorceress default", &Encounter{Boss: NameAndariel, Class: "sorceress"}, 0, 50},
		{"no row", nil, 0, 50},
		{"paladin row", &Encounter{Boss: NameAndariel, Class: "paladin", DrinkPct: 70}, 0, 70},
		{"sorceress knob over row", &Encounter{Boss: NameAndariel, Class: "sorceress", DrinkPct: 70}, 80, 80},
		{"paladin knob over script", &Encounter{Boss: NameAndariel, Class: "paladin"}, 70, 70},
	} {
		r := &runner{s: s, enc: c.enc, o: Opts{DrinkPct: c.knob}}
		if got := r.drinkLine(); got != c.want {
			t.Errorf("%s: drink line %d, want %d", c.name, got, c.want)
		}
	}
}
