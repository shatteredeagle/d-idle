package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// Card brokefix, seeds 6240 and 6241 (row level.fresh-andariel-amazon-broke): the forced-broke start holds the class's
// start Javelin in the pack ("inventory contents ... jav x1" in the bot log) beside the worn Short Bow with no quiver.
// meleeExitDue read that stack as the javelin fallback and never took the bow off; on the bow path the pack Javelin is
// not in use, so the exit must fire at gold 5 and 27 for the Amazon. The Paladin (no meleeExit row) keeps its bow.
func TestAmmoMeleeExitStartJavelinInPack(t *testing.T) {
	geartest.Need(t)
	for _, c := range []struct {
		class    d2.Class
		gold     int
		wantHand string
	}{
		{d2.Amazon, 5, ""}, {d2.Amazon, 27, ""}, {d2.Paladin, 5, "sbw"}, {d2.Paladin, 27, "sbw"},
	} {
		r := ammoHero(t, c.class, "bow", 0, c.gold, 0)
		r.Env.Tune.Town.AmmoMeleeExit = 1
		r.W.Add("jav", d2.ContInventory, 9, 3)
		if _, err := r.T.Chores(context.Background(), town.ChorePlan{Ammo: true}); err != nil {
			t.Fatalf("%v gold %d: %v", c.class, c.gold, err)
		}
		if got := meleeHand(r); got != c.wantHand {
			t.Errorf("%v gold %d: right hand %q, want %q", c.class, c.gold, got, c.wantHand)
		}
	}
}
