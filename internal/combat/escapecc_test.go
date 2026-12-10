package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

func ccTarget(x, y int, dist float64, boss bool) Target {
	return Target{Unit: d2.Unit{X: x, Y: y}, Dist: dist, Boss: boss}
}

// Two classes: the Barbarian row is Howl, the Necromancer row is Terror, the Sorceress has none (no silent fallback).
func TestEscapeCCRowsPerClass(t *testing.T) {
	cases := []struct {
		class d2.Class
		want  string
	}{{d2.Barbarian, "Howl"}, {d2.Necromancer, "Terror"}, {d2.Sorceress, ""}, {d2.Paladin, ""}}
	for _, c := range cases {
		rows := ProfileFor(c.class, "").EscapeCC
		if c.want == "" {
			if len(rows) != 0 {
				t.Errorf("%v: rows %v, want none", c.class, rows)
			}
			continue
		}
		if len(rows) != 1 || rows[0].Name != c.want {
			t.Errorf("%v: rows %v, want %s", c.class, rows, c.want)
		}
	}
}

func TestEscapeCCPick(t *testing.T) {
	p := &d2.Player{MaxMana: 100, Mana: 50}
	known := map[string]SkillSpec{"Howl": {ID: 130, Name: "Howl", Cost: 4}}
	rows := []EscapeCCRule{{Name: "Howl", Source: "S"}}
	hs := []Target{ccTarget(10, 10, 8, false), ccTarget(12, 10, 3, false)}
	sp, at, ok := escapeCCPick(rows, known, p, hs)
	if !ok || sp.Name != "Howl" || at != (input.Point{X: 12, Y: 10}) {
		t.Fatalf("got %v %v %v, want Howl at the nearest hostile", sp.Name, at, ok)
	}
	// a boss nearest: never
	if _, _, ok := escapeCCPick(rows, known, p, []Target{ccTarget(10, 10, 8, false), ccTarget(12, 10, 3, true)}); ok {
		t.Fatal("cast with a boss nearest")
	}
	// a boss farther away does not stop it
	if _, _, ok := escapeCCPick(rows, known, p, []Target{ccTarget(10, 10, 3, false), ccTarget(12, 10, 9, true)}); !ok {
		t.Fatal("a far boss stopped the cast")
	}
	// inert: skill not known, no mana, no rows, no hostiles
	if _, _, ok := escapeCCPick(rows, map[string]SkillSpec{}, p, hs); ok {
		t.Fatal("cast an unknown skill")
	}
	if _, _, ok := escapeCCPick(rows, known, &d2.Player{MaxMana: 100, Mana: 1}, hs); ok {
		t.Fatal("cast without mana")
	}
	if _, _, ok := escapeCCPick(nil, known, p, hs); ok {
		t.Fatal("cast without a row")
	}
	if _, _, ok := escapeCCPick(rows, known, p, nil); ok {
		t.Fatal("cast without a hostile")
	}
}

func TestValidateEscapeCC(t *testing.T) {
	good := EscapeCCRule{Name: "Howl", Source: "S x"}
	if err := validateEscapeCC([]Profile{{Class: "x", EscapeCC: []EscapeCCRule{good}}}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []EscapeCCRule{{Name: "", Source: "S"}, {Name: "Howl"}} {
		if validateEscapeCC([]Profile{{Class: "x", EscapeCC: []EscapeCCRule{r}}}) == nil {
			t.Errorf("row %+v accepted", r)
		}
	}
	if validateEscapeCC([]Profile{{Class: "x", EscapeCC: []EscapeCCRule{good, good}}}) == nil {
		t.Error("duplicate accepted")
	}
}

// The Necromancer row (Terror) takes the same rules as Howl: nearest hostile, never with a boss nearest, from the profile data.
func TestEscapeCCNecromancerTerror(t *testing.T) {
	rows := ProfileFor(d2.Necromancer, "").EscapeCC
	known := map[string]SkillSpec{"Terror": {ID: 77, Name: "Terror", Cost: 9}}
	p := &d2.Player{MaxMana: 100, Mana: 50}
	if sp, _, ok := escapeCCPick(rows, known, p, []Target{ccTarget(12, 10, 3, false)}); !ok || sp.Name != "Terror" {
		t.Fatalf("got %v %v, want Terror", sp.Name, ok)
	}
	if _, _, ok := escapeCCPick(rows, known, p, []Target{ccTarget(12, 10, 3, true), ccTarget(10, 10, 8, false)}); ok {
		t.Fatal("Terror with a boss nearest")
	}
}
