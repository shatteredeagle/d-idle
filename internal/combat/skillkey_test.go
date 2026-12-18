package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

type idSim struct{ *sim }

func (idSim) CastSkill(int, input.Point) error { return nil }

// A skill learned mid-game has no pseudo key (Rig.BindSkills runs only at prepare and level-up rebinds). On the d2d
// backend, which casts by id, it must still be usable; on a hotkey-only backend it still needs its key.
func TestMidGameSkillReachableByID(t *testing.T) {
	h := newHarness(t)
	s, _ := h.s.snapshot()
	p := s.Player
	p.RightSkill = 0

	// Sorceress: Charged Bolt learned after the keys were set (Fire Bolt only), then picked ahead of Fire Bolt.
	h.f.SetHotkeys(map[int]string{36: "f8"})
	p.Level = 3
	p.Skills = []d2.Skill{{ID: 36, Level: 1}, {ID: 38, Level: 2}}
	cb := KnownSkills(p, h.f.cat, h.f.keys)["Charged Bolt"]
	if h.f.skillUsable(p, cb) {
		t.Fatalf("hotkey-only backend: unbound Charged Bolt must not be usable")
	}
	h.f.e.In = idSim{h.s}
	if !h.f.skillUsable(p, cb) {
		t.Fatalf("by-id backend: Charged Bolt without a key must be usable")
	}
	if a := h.f.attackSkills(p); len(a) == 0 || a[0].Name != "Charged Bolt" {
		t.Fatalf("Sorceress attack order %v, want Charged Bolt first", a)
	}

	// Paladin: Zeal learned with no key (second class, from the existing Paladin harness).
	ph, g := newHandGame(t)
	ph.f.e.In = idHand{g}
	ph.f.SetHotkeys(nil)
	g.p.RightSkill = 98
	g.p.Skills = []d2.Skill{{ID: 0, Level: 1}, {ID: 98, Level: 8}, {ID: 106, Level: 1}}
	zeal := KnownSkills(g.p, ph.f.cat, ph.f.keys)["Zeal"]
	if !ph.f.skillUsable(g.p, zeal) {
		t.Fatalf("Paladin Zeal without a key must be usable on a by-id backend")
	}
	if g2, _ := newHandGame(t); g2.f.skillUsable(g.p, zeal) {
		t.Fatalf("Paladin on a hotkey-only backend must still need the key")
	}
}

type idHand struct{ *handGame }

func (idHand) CastSkill(int, input.Point) error { return nil }
