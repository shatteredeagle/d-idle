package combat

import (
	"slices"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
)

// Card blockedtier: profile lists drop a blocked skill silently even without an avoid entry (Sorceress Lightning),
// and a move row refuses one (Paladin Charge). Playable says no for both.
func TestProfileListsSkipBlocked(t *testing.T) {
	all := func(string) bool { return true }
	sorc := *ProfileFor(d2.Sorceress, "lightning")
	sorc.Avoid = nil // the block holds on its own
	for clvl := 1; clvl <= 99; clvl++ {
		for _, r := range []delivery.Rotation{sorc.Rotation(clvl, all), sorc.Preset().At(clvl, all)} {
			for _, s := range r.Slots {
				if Blocked(s.Skill) {
					t.Fatalf("clvl %d: blocked %s in the rotation or the example preset", clvl, s.Skill)
				}
			}
		}
	}
	for _, n := range []string{"Lightning", "Chain Lightning", "Charge"} {
		if !Blocked(n) || Playable(n) {
			t.Errorf("%s: blocked %v playable %v", n, Blocked(n), Playable(n))
		}
	}
	if Blocked("Zeal") || Blocked("Ice Bolt") {
		t.Error("an unblocked skill reads as blocked")
	}
}

func TestMoveRowRefusesBlocked(t *testing.T) {
	h, g := newHandGame(t)
	g.p.Level = 20
	pr := h.f.profileFor(g.p)
	i := slices.IndexFunc(pr.Moves, func(m MoveRule) bool { return m.Name == "Charge" })
	if i < 0 {
		t.Skip("the Paladin profile has no Charge row")
	}
	if _, why := h.f.moveSpec(g.p, &pr.Moves[i]); why != MoveBlocked {
		t.Errorf("Charge move row: %q, want %q", why, MoveBlocked)
	}
}

// unblock lifts a block for one test (the package's tests are not parallel): the move driver's mechanics stay tested
// on a second class while the block itself is TestMoveRowRefusesBlocked.
func unblock(t testing.TB, skill string) {
	db := loadClassData()
	was := db.blocked[skill]
	delete(db.blocked, skill)
	t.Cleanup(func() {
		if was {
			db.blocked[skill] = true
		}
	})
}
