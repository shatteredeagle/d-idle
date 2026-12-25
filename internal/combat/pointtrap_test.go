package combat

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Card pointtrap (TASK-74865): offline pin of the Sorceress row of combat.point-spell-hits. One Blizzard point, a pack
// of Fallen, combat.deliveryUpkeep 2. The row asserts `combat aim summary ... hits=[1-9]`, which is AimCounts.Aimed
// of the fight. With the mana the level implies the fight loop aims Blizzard at the pack; with the 35 mana of a
// fresh Sorceress (what the 2026-11-29 diagnosis read, docs/probes/fight-row-rebase-2026-11-29.md) it casts at most
// once. The test fixes where the counter moves, so a RED row can be told from a code regression.
func TestPointSpellRowAimsOnlyWithMana(t *testing.T) {
	for _, c := range []struct {
		name      string
		mana      int
		wantAimed bool
	}{{"level mana", 300, true}, {"fresh sorceress mana", 12, false}} {
		h := newHarness(t, func(tu *env.Tuning) { tu.Combat.DeliveryUpkeep = 2 })
		h.f.Build = BuildBlizzard
		h.f.SetHotkeys(map[int]string{59: "f6", 36: "f8"})
		h.s.skills = []d2.Skill{{ID: 59, Level: 1}, {ID: 36, Level: 1}}
		h.s.clvl, h.s.instantCast = 30, true
		h.s.mana, h.s.maxM, h.s.castDmg = float64(c.mana), float64(c.mana), 4
		for i := 0; i < 14; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 112+float64(i%4)*2, 96+float64(i/4)*2, 40, 0, 0)
		}
		_, _ = h.f.Clear(context.Background(), ClearOpts{Timeout: 30 * time.Second})
		n := h.f.AimCounts()
		t.Logf("%s: aim counts %+v rows %d", c.name, n, len(h.f.aim.rows))
		if got := n.Aimed > 0; got != c.wantAimed {
			t.Errorf("%s: aimed %d, want aimed>0 = %v", c.name, n.Aimed, c.wantAimed)
		}
	}
}

// Card pointtrap (TASK-74865): the gates that keep assassinTick from laying a trap, one arm each, so a RED
// combat.traps-stand row (no `combat trap` line) can be sorted by the state the fight saw. The trap planner is not
// behind combat.deliveryUpkeep: only its aim-row path is. Today's behaviour, pinned with its reason:
//   - a sentry that is not learned (level 0) is not in KnownSkills, so nothing is planned for it;
//   - a learned sentry with no key and no cast-by-id backend is not usable (skillUsable), so nothing is laid;
//   - planTrap keeps a reserve of one more cast: a sentry needs 2 x its cost in mana;
//   - Death Sentry alone lays only on a corpse, so a pack with no corpse gets none.
func TestTrapNotLaidGates(t *testing.T) {
	pack := func(w *nworld) {
		w.snap.Monsters = []d2.Unit{mon(2, 1, 109, 100), mon(3, 1, 110, 101), mon(4, 1, 110, 99)}
	}
	for _, c := range []struct {
		name   string
		skills map[int]int
		keys   map[int]string
		mana   int
		laid   bool
	}{
		{"learned, keyed, mana for two casts", map[int]int{idLtSent: 4}, map[int]string{idLtSent: "f6"}, 30, true},
		{"mana one below two casts", map[int]int{idLtSent: 4}, map[int]string{idLtSent: "f6"}, 29, false},
		{"not learned (point not applied)", map[int]int{idLtSent: 0}, map[int]string{idLtSent: "f6"}, 200, false},
		{"learned but no key", map[int]int{idLtSent: 4}, nil, 200, false},
		{"death sentry only, no corpse", map[int]int{idDeathSent: 1}, map[int]string{idDeathSent: "f7"}, 200, false},
	} {
		h, w := trapWorld(t, c.skills)
		h.f.SetHotkeys(c.keys)
		w.snap.Player.Mana = c.mana
		pack(w)
		acted, err := h.f.assassinTick(context.Background(), w.snap)
		if err != nil || acted != c.laid {
			t.Errorf("%s: acted %v (casts %v) err %v, want laid %v", c.name, acted, w.casts, err, c.laid)
		}
	}
}
