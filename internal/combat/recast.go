package combat

import (
	"fmt"
	"time"
)

// Recast rows (card kolbotskills; docs/research/kolbot-skill-matrix-2026-12-05.md). A recast row is the shortest time
// between two casts of one attack skill, as profile data: the skill is left out of the attack list until the
// interval has passed, so the band falls through to the next skill. It is the rule behind Kolbot's
// Config.LightningFuryDelay (10 s) and Config.PoisonNovaDelay (2 s): a skill whose first cast does the work and whose
// repeat only burns mana, though skills.txt gives it no cooldown. A skill without a row keeps the cooldown of
// skills.txt (SkillSpec.Delay); a row only ever lengthens it. A profile without rows behaves as before.

// RecastRule is one recast row of a profile.
type RecastRule struct {
	Name  string `json:"name"`
	MinMs int    `json:"minMs"`
	// Source says where MinMs comes from: V, S or U first. Required.
	Source string `json:"source"`
}

const (
	recastMinMs = 500
	recastMaxMs = 120000
)

// recastDelay is the profile's minimum interval for the skill, 0 when it has no row.
func (p *Profile) recastDelay(name string) time.Duration {
	if p == nil {
		return 0
	}
	for _, r := range p.Recasts {
		if r.Name == name {
			return time.Duration(r.MinMs) * time.Millisecond
		}
	}
	return 0
}

// withRecast lengthens the skill's cooldown to the profile's recast interval.
func (p *Profile) withRecast(sp SkillSpec) SkillSpec {
	if d := p.recastDelay(sp.Name); d > sp.Delay {
		sp.Delay = d
	}
	return sp
}

// validateRecasts checks the recast rows at load time: an error names the profile and the row.
func validateRecasts(ps []Profile, skills map[string]skillMeta) error {
	for i := range ps {
		p := &ps[i]
		seen := map[string]bool{}
		for _, r := range p.Recasts {
			switch {
			case r.Name == "":
				return fmt.Errorf("profile %q: recast row without a name", p.ProfileID())
			case seen[r.Name]:
				return fmt.Errorf("profile %q: recast row %q twice", p.ProfileID(), r.Name)
			case r.MinMs < recastMinMs || r.MinMs > recastMaxMs:
				return fmt.Errorf("profile %q: recast row %q: minMs %d outside %d..%d", p.ProfileID(), r.Name, r.MinMs, recastMinMs, recastMaxMs)
			case !validSource(r.Source):
				return fmt.Errorf("profile %q: recast row %q has no source tag (start with V, S or U)", p.ProfileID(), r.Name)
			}
			if m, ok := skills[r.Name]; ok && (m.Kind == KindBuff || m.Kind == KindAura || m.Kind == KindSummon) {
				return fmt.Errorf("profile %q: recast row %q: only attack skills take a recast interval", p.ProfileID(), r.Name)
			}
			seen[r.Name] = true
		}
	}
	return nil
}
