package bot

import (
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
)

// The Runner's drink sites read the Fighter's resolver (card sldrink-one-bot): with a profile drink row the row's
// lines, without one the knobs exactly as resource.FromEnv gave them before. Two classes: the Sorceress has rows,
// the Paladin has none (sldrinkrows D4).
func TestRunnerDrinkLinesFollowTheResolver(t *testing.T) {
	g := newRig(t)
	base := g.r.e.Tune.Combat
	old := resource.FromEnv(*g.r.e.Tune) // the path before the change
	for _, c := range []struct {
		class   d2.Class
		build   string
		hasRow  bool
		wantLfe int
	}{
		{d2.Sorceress, "", true, 75},
		{d2.Paladin, "", true, 75}, // card slpaldrink: every class has a row now
	} {
		g.r.cfg.LevelerBuild = c.build
		p := &d2.Player{Class: c.class, Level: 1}
		b, err := g.r.combatBuildOf(p)
		if err != nil {
			t.Fatalf("%s: %v", c.class, err)
		}
		want, err := combat.ResolveDrink(c.class, b, base)
		if err != nil {
			t.Fatalf("%s: %v", c.class, err)
		}
		if got := g.r.drinkLines(p); got != want {
			t.Fatalf("%s: drinkLines %+v, resolver %+v", c.class, got, want)
		}
		rt := g.r.resTuning(p)
		if rt.DrinkLifePct != c.wantLfe {
			t.Fatalf("%s: life line %d, want %d", c.class, rt.DrinkLifePct, c.wantLfe)
		}
		if !c.hasRow && rt != old {
			t.Fatalf("%s has no drink row: tuning differs from resource.FromEnv\n got %+v\nwant %+v", c.class, rt, old)
		}
	}
	if g.r.resTuning(nil) != old {
		t.Fatal("no player: the knobs must stand")
	}
}
