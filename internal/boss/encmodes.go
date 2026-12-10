package boss

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// EncModes is the optional per-mode override block of an encounter row (ADR 0035, card bossmoderows). It changes
// VALUES of fields the row already has, never the tactic. Softcore has no block: the row itself is the softcore row.
type EncModes struct {
	Hardcore *EncOverride `json:"hardcore,omitempty"`
}

// EncOverride lists the overridable numbers; a nil field keeps the row's value. Source is required (V, S or U first).
type EncOverride struct {
	RetreatPct      *int   `json:"retreatPct,omitempty"`
	ChickenPct      *int   `json:"chickenPct,omitempty"`
	DrinkPct        *int   `json:"drinkPct,omitempty"`
	PullMinPct      *int   `json:"pullMinPct,omitempty"`
	CrowdN          *int   `json:"crowdN,omitempty"`
	CrowdRetreatPct *int   `json:"crowdRetreatPct,omitempty"`
	PullMinPotions  *int   `json:"pullMinPotions,omitempty"`
	Source          string `json:"source"`
}

// UnmarshalJSON is strict: an unknown mode or field is an error that names it.
func (m *EncModes) UnmarshalJSON(b []byte) error {
	type plain EncModes
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(m))
}

// UnmarshalJSON is strict, like EncModes.
func (o *EncOverride) UnmarshalJSON(b []byte) error {
	type plain EncOverride
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(o))
}

func validSourceTag(s string) bool {
	return s == "V" || s == "S" || s == "U" || strings.HasPrefix(s, "V ") || strings.HasPrefix(s, "S ") || strings.HasPrefix(s, "U ")
}

func (o *EncOverride) empty() bool {
	return o.RetreatPct == nil && o.ChickenPct == nil && o.DrinkPct == nil && o.PullMinPct == nil &&
		o.CrowdN == nil && o.CrowdRetreatPct == nil && o.PullMinPotions == nil
}

func (o *EncOverride) applyTo(e *Encounter) {
	set := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	set(&e.RetreatPct, o.RetreatPct)
	set(&e.ChickenPct, o.ChickenPct)
	set(&e.DrinkPct, o.DrinkPct)
	set(&e.PullMinPct, o.PullMinPct)
	set(&e.CrowdN, o.CrowdN)
	set(&e.CrowdRetreatPct, o.CrowdRetreatPct)
	set(&e.PullMinPotions, o.PullMinPotions)
}

// ForMode returns the row for a mode ("" and "softcore" keep the row; "hardcore" merges the row's hardcore block over
// it and validates the result with the same rules as a plain row). An unknown mode is an error that names it.
func (e Encounter) ForMode(mode string) (Encounter, error) {
	switch mode {
	case "", "softcore":
		return e, nil
	case "hardcore":
	default:
		return Encounter{}, fmt.Errorf("encounter %s: unknown mode %q", e.Boss, mode)
	}
	if e.Modes == nil || e.Modes.Hardcore == nil {
		return e, nil
	}
	o := e.Modes.Hardcore
	if o.empty() {
		return Encounter{}, fmt.Errorf("encounter %s: modes.hardcore sets no field", e.Boss)
	}
	if !validSourceTag(o.Source) {
		return Encounter{}, fmt.Errorf("encounter %s: modes.hardcore needs a source tag (V, S or U)", e.Boss)
	}
	out := e
	o.applyTo(&out)
	if err := out.Validate(); err != nil {
		return Encounter{}, fmt.Errorf("modes.hardcore: %w", err)
	}
	return out, nil
}
