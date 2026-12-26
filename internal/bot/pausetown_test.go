package bot

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// stayTown records the ToTown call but leaves the hero in the field, like a trip that did not get out.
type stayTown struct {
	*fakeTown
	err error
}

func (s stayTown) ToTown(ctx context.Context) error {
	s.w.call("totown")
	return s.err
}

// Card pausetown: the ladder's pause step with hostiles near makes one town trip first; with no way to town it still pauses.
func TestFailsafePauseGoesToTownWhenHostilesNear(t *testing.T) {
	for _, tc := range []struct {
		name  string
		class d2.Class
		err   error
	}{
		{"melee, portal available", d2.Paladin, nil},
		{"caster, portal available", d2.Sorceress, nil},
		{"melee, no way to town", d2.Paladin, town.ErrNoPortal},
		{"caster, no way to town", d2.Sorceress, town.ErrNoPortal},
	} {
		g := failsafeRig(t)
		g.r.d.Town = stayTown{g.town, tc.err}
		g.mover.exploreFn = blockExplore
		g.w.set(func(w *world) { w.area = 2; w.class = tc.class })
		// a hostile within the clear radius that nothing kills; a new game wipes monsters, so the last rung brings it back
		g.r.d.Restart = func(ctx context.Context) error { g.w.call("restart"); g.w.addMonster(900, 10, 3, 0); return nil }
		g.fight.clearNothing = true
		g.run()
		g.r.Start(farm("Blood Moor"))
		assertPausedWithReason(t, g)
		log := g.w.log()
		g.finish()
		i, j := strings.LastIndex(log, "restart"), strings.LastIndex(log, "totown")
		if i < 0 || j < i {
			t.Fatalf("%s: no town trip after the last ladder rung: %s", tc.name, log)
		}
	}
}

func TestFailsafePauseWithoutHostilesDoesNotTrip(t *testing.T) {
	g := failsafeRig(t)
	g.r.d.Town = stayTown{g.town, nil}
	g.mover.exploreFn = blockExplore
	g.w.set(func(w *world) { w.area = 2 })
	g.run()
	defer g.finish()
	g.r.Start(farm("Blood Moor"))
	assertPausedWithReason(t, g)
	if log := g.w.log(); strings.LastIndex(log, "totown") > strings.LastIndex(log, "restart") {
		t.Fatalf("a town trip with nothing hostile near: %s", log)
	}
}
