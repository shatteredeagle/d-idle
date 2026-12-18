package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// On d2d an aura learned after the last Rig.BindSkills has no pseudo key. The ladder must still pick it: the apply
// goes through the right-skill popup, not a key (the recert run never had an aura for this reason).
func TestAuraWantedWithoutKeyOnD2D(t *testing.T) {
	for _, tc := range []struct {
		name, aura string
		id         int
	}{{"Might", "Might", 102}, {"Concentration", "Concentration", 120}} {
		t.Run(tc.name, func(t *testing.T) {
			h, _ := newHandGame(t)
			cat := palCatalog()
			if tc.id == 120 {
				sp := *cat.Skills[102]
				sp.ID, sp.Key, sp.Name = 120, tc.aura, tc.aura
				cat.Skills[120] = &sp
			}
			h.f.SetCatalog(cat)
			p := palPlayer()
			p.RightSkill = 0
			p.Level = 18
			if tc.id == 120 {
				p.Skills = append(p.Skills, d2.Skill{ID: 120, Level: 3})
			}
			h.f.SetHotkeys(nil)
			pr := h.f.profileFor(p)

			h.f.D2D = false
			if sp, ok := h.f.wantAura(p, pr, nil, false); ok {
				t.Fatalf("game.exe path: %s picked with no key and not selected", sp.Name)
			}
			h.f.D2D = true
			sp, ok := h.f.wantAura(p, pr, &Target{}, false)
			if !ok || sp.ID == 0 || sp.Key != "" {
				t.Fatalf("d2d: no aura wanted without a key: %+v ok=%v", sp, ok)
			}
		})
	}
}

// A class whose profile has no aura gets none, keyed or not.
func TestNoAuraClassStaysWithoutAuraOnD2D(t *testing.T) {
	h := newHarness(t)
	h.f.D2D = true
	s, _ := h.s.snapshot()
	if up, err := h.f.KeepAura(t.Context(), s, nil, true); err != nil || up {
		t.Fatalf("no-aura class applied an aura: %v %v", up, err)
	}
}
