package combat

import (
	"fmt"

	"d2lod-bot/internal/env"
)

// SafetyRule is a profile's override of the crowd numbers of the survival ladder (card barbsme, lever "portal first";
// the SME review docs/probes/barbarian-sme-review-2026-12-06.md). It reuses the crowd rule of crowd.go and the town
// portal decision unchanged: a melee class that meets crowds of fewer than the global CrowdN (8) leaves by town portal
// at CrowdPortalPct while the chicken line (combat.chickenPct) stays the last resort. A zero field keeps the knob.
type SafetyRule struct {
	CrowdN         int    `json:"crowdN,omitempty"`         // hostiles within 8 subtiles that make a crowd
	CrowdPortalPct int    `json:"crowdPortalPct,omitempty"` // town portal at or below this life percent in a crowd
	Source         string `json:"source,omitempty"`         // V, S or U first; required when a field is set
}

// apply returns t with the rule's non-zero fields in place of the knobs.
func (r *SafetyRule) apply(t env.CombatTuning) env.CombatTuning {
	if r == nil {
		return t
	}
	if r.CrowdN > 0 {
		t.CrowdN = r.CrowdN
	}
	if r.CrowdPortalPct > 0 {
		t.CrowdPortalPct = r.CrowdPortalPct
	}
	return t
}

// validateSafety checks the rows at load time: an error names the profile.
func validateSafety(ps []Profile) error {
	for i := range ps {
		p, r := &ps[i], ps[i].Safety
		if r == nil {
			continue
		}
		switch {
		case r.CrowdN < 0 || r.CrowdPortalPct < 0 || r.CrowdPortalPct > 90:
			return fmt.Errorf("profile %q: safety crowdN or crowdPortalPct out of range", p.ProfileID())
		case (r.CrowdN > 0 || r.CrowdPortalPct > 0) && !validSource(r.Source):
			return fmt.Errorf("profile %q: safety needs a source tag (V, S or U)", p.ProfileID())
		}
	}
	return nil
}
