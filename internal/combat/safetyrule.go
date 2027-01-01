package combat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"d2lod-bot/internal/env"
)

// SafetyRule is a profile's override of the crowd numbers of the survival ladder (card barbsme, lever "portal first";
// the SME review docs/probes/barbarian-sme-review-2026-12-06.md). It reuses the crowd rule of crowd.go and the town
// portal decision unchanged: a melee class that meets crowds of fewer than the global CrowdN (8) leaves by town portal
// at CrowdPortalPct while the chicken line (combat.chickenPct) stays the last resort. A zero field keeps the knob.
type SafetyRule struct {
	CrowdN         int `json:"crowdN,omitempty"`         // hostiles within 8 subtiles that make a crowd
	CrowdPortalPct int `json:"crowdPortalPct,omitempty"` // town portal at or below this life percent in a crowd
	// Card mercchurn: per-profile values of combat.mercLeaveHoldSec and combat.crowdDrinkFirstN (0 keeps the knob).
	MercLeaveHoldSec int `json:"mercLeaveHoldSec,omitempty"`
	CrowdDrinkFirstN int `json:"crowdDrinkFirstN,omitempty"`
	// LeaveCastMs and LeaveMarginMs are the time-left rule of card leavetime (combat.leaveTime): the portal opens when life over
	// the recent loss rate falls below LeaveCastMs+LeaveMarginMs. 0 LeaveCastMs = the rule is off for this profile.
	LeaveCastMs   int `json:"leaveCastMs,omitempty"`   // decision-to-zone time of this build's portal trip
	LeaveMarginMs int `json:"leaveMarginMs,omitempty"` // extra time kept above it
	// LeaveMinSpanMs is the shortest life-trail span a loss rate is read from; 0 = leaveMinSpan (1000 ms). At most leaveWindow.
	LeaveMinSpanMs int    `json:"leaveMinSpanMs,omitempty"`
	Source         string `json:"source,omitempty"` // V, S or U first; required when a field is set
	// Modes holds optional per-mode value overrides (ADR 0035, card bossmoderows); nil = this block for every mode.
	Modes *SafetyModes `json:"modes,omitempty"`
}

// SafetyModes is the per-mode block of a safety rule. Softcore has none: the rule itself is the softcore row.
type SafetyModes struct {
	Hardcore *SafetyOverride `json:"hardcore,omitempty"`
}

// SafetyOverride replaces values the rule already has; a nil field keeps the rule's value. Source is required.
type SafetyOverride struct {
	CrowdN         *int   `json:"crowdN,omitempty"`
	CrowdPortalPct *int   `json:"crowdPortalPct,omitempty"`
	Source         string `json:"source"`
}

// UnmarshalJSON is strict: an unknown mode or field is an error that names it.
func (m *SafetyModes) UnmarshalJSON(b []byte) error {
	type plain SafetyModes
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(m))
}

// UnmarshalJSON is strict, like SafetyModes.
func (o *SafetyOverride) UnmarshalJSON(b []byte) error {
	type plain SafetyOverride
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(o))
}

// ForMode returns the rule for a mode: "" and "softcore" keep it, "hardcore" merges the rule's hardcore block over it
// and validates the result like a plain rule. A nil rule stays nil; an unknown mode is an error that names it.
func (r *SafetyRule) ForMode(mode string) (*SafetyRule, error) {
	switch mode {
	case "", "softcore":
		return r, nil
	case "hardcore":
	default:
		return nil, fmt.Errorf("safety rule: unknown mode %q", mode)
	}
	if r == nil || r.Modes == nil || r.Modes.Hardcore == nil {
		return r, nil
	}
	o := r.Modes.Hardcore
	if o.CrowdN == nil && o.CrowdPortalPct == nil {
		return nil, fmt.Errorf("safety rule: modes.hardcore sets no field")
	}
	if !validSource(o.Source) {
		return nil, fmt.Errorf("safety rule: modes.hardcore needs a source tag (V, S or U)")
	}
	out := *r
	if o.CrowdN != nil {
		out.CrowdN = *o.CrowdN
	}
	if o.CrowdPortalPct != nil {
		out.CrowdPortalPct = *o.CrowdPortalPct
	}
	if err := out.check(); err != nil {
		return nil, fmt.Errorf("modes.hardcore: %w", err)
	}
	return &out, nil
}

func (r *SafetyRule) check() error {
	switch {
	case r.MercLeaveHoldSec < 0 || r.MercLeaveHoldSec > 600 || r.CrowdDrinkFirstN < 0 || r.CrowdDrinkFirstN > 12:
		return fmt.Errorf("safety mercLeaveHoldSec or crowdDrinkFirstN out of range")
	case r.CrowdN < 0 || r.CrowdPortalPct < 0 || r.CrowdPortalPct > 90:
		return fmt.Errorf("safety crowdN or crowdPortalPct out of range")
	case r.LeaveMinSpanMs < 0 || time.Duration(r.LeaveMinSpanMs)*time.Millisecond > leaveWindow:
		return fmt.Errorf("safety leaveMinSpanMs %d out of range (0 to %d)", r.LeaveMinSpanMs, leaveWindow.Milliseconds())
	case r.LeaveCastMs < 0 || r.LeaveCastMs > 20000 || r.LeaveMarginMs < 0 || r.LeaveMarginMs > 20000:
		return fmt.Errorf("safety leaveCastMs or leaveMarginMs out of range")
	case (r.CrowdN > 0 || r.MercLeaveHoldSec > 0 || r.CrowdDrinkFirstN > 0 || r.CrowdPortalPct > 0 || r.LeaveCastMs > 0 || r.LeaveMarginMs > 0 || r.LeaveMinSpanMs > 0) && !validSource(r.Source):
		return fmt.Errorf("safety needs a source tag (V, S or U)")
	}
	return nil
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
	if r.MercLeaveHoldSec > 0 {
		t.MercLeaveHoldSec = r.MercLeaveHoldSec
	}
	if r.CrowdDrinkFirstN > 0 {
		t.CrowdDrinkFirstN = r.CrowdDrinkFirstN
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
		if err := r.check(); err != nil {
			return fmt.Errorf("profile %q: %w", p.ProfileID(), err)
		}
		if _, err := r.ForMode("hardcore"); err != nil {
			return fmt.Errorf("profile %q: %w", p.ProfileID(), err)
		}
	}
	return nil
}

// leaveNeedSec is the time the portal trip needs plus its margin, the line the time left is held against (card leavetime).
// 0 for a missing rule or one with no cast time: the rule is off.
func (r *SafetyRule) leaveNeedSec() float64 {
	if r == nil || r.LeaveCastMs <= 0 {
		return 0
	}
	return float64(r.LeaveCastMs+r.LeaveMarginMs) / 1000
}

// leaveMinSpanOf is the span a loss rate is read from: the rule's, else leaveMinSpan.
func (r *SafetyRule) leaveMinSpanOf() time.Duration {
	if r == nil || r.LeaveMinSpanMs <= 0 {
		return leaveMinSpan
	}
	return time.Duration(r.LeaveMinSpanMs) * time.Millisecond
}
