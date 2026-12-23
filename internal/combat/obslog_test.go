package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/resource"
)

// Card obsdps: one `obs dps` line per fight, with observed, static and known, for a caster and a melee build; it
// re-arms after the fight and writes nothing when the guard does not test the damage terms.
func TestObsDpsLine(t *testing.T) {
	for _, cls := range builds {
		t.Run(cls.String(), func(t *testing.T) {
			h := newHarness(t)
			buf := logTo(h)
			h.s.class = cls
			g := resource.CastGuard{Mode: 1, ExposureSec: 3.5, LifeFrac: 0.5, DmgKnown: true, Incoming: 900, ObsKnown: true, ObsDps: 12}
			in := SafetyInput{Life: 80, Max: 100, InFight: true, Staged: true, CastGuard: g}
			count := func() int { return strings.Count(buf.String(), "obs dps") }
			h.f.noteObsDps(in)
			h.f.noteObsDps(in)
			if count() != 1 {
				t.Fatalf("lines in one fight = %d, want 1:\n%s", count(), buf.String())
			}
			for _, w := range []string{"observed=12", "static=900", "known=true", "boss=true"} {
				if !strings.Contains(buf.String(), w) {
					t.Errorf("missing %q in %s", w, buf.String())
				}
			}
			h.f.noteObsDps(SafetyInput{}) // fight over
			h.f.noteObsDps(in)
			if count() != 2 {
				t.Errorf("lines after a second fight = %d, want 2", count())
			}
			h.f.noteObsDps(SafetyInput{}) // re-arm, then a guard that does not test damage
			in.CastGuard.Mode = 0
			h.f.noteObsDps(in)
			if count() != 2 {
				t.Errorf("mode 0 logged: %d lines", count())
			}
		})
	}
}
