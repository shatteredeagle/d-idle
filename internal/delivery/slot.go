package delivery

import "fmt"

// AttackWhen is the condition of an attack slot (card slotwhen; the Kolbot slot idea: boss, trash and immune
// fallback are rows with a condition, not branches in code). Every field left out holds always, so an empty value is
// today's unconditioned attack. The numbers are rules of ours (U) until a measured run says otherwise.
type AttackWhen struct {
	// TargetIs limits the slot to these target kinds: "boss", "elite" (a unique, champion or minion of a unique);
	// empty means every target.
	TargetIs []string `json:"targetIs,omitempty"`
	// CrowdWithin wants at least N living hostiles within Radius subtiles of the hero.
	CrowdWithin *Crowd `json:"crowdWithin,omitempty"`
	// TargetLifeAbovePct is the target life percent the cast needs to be above, per difficulty ("normal",
	// "nightmare", "hell"); a difficulty without an entry keeps the slot's own knob.
	TargetLifeAbovePct map[string]int `json:"targetLifeAbovePct,omitempty"`
	// MaxCastsPerTarget caps the casts of this slot on one target; nil keeps the slot's own knob, 0 switches it off.
	MaxCastsPerTarget *int `json:"maxCastsPerTarget,omitempty"`
	// OnlyWhenBlocked offers the slot only when no other attack of the hero can hurt the target (immune fallback).
	OnlyWhenBlocked bool `json:"onlyWhenBlocked,omitempty"`
}

// Crowd is a hostile count within a radius in subtiles.
type Crowd struct {
	N      int `json:"n"`
	Radius int `json:"radius"`
}

// Target kinds and difficulty names the AttackWhen words accept.
var (
	attackTargetKinds = map[string]bool{"boss": true, "elite": true}
	attackDifficulty  = map[string]bool{"normal": true, "nightmare": true, "hell": true}
)

// Validate names the first field that is not a known word or is out of range.
func (w AttackWhen) Validate() error {
	for _, k := range w.TargetIs {
		if !attackTargetKinds[k] {
			return fmt.Errorf("targetIs %q is not boss or elite", k)
		}
	}
	if c := w.CrowdWithin; c != nil && (c.N < 1 || c.Radius < 1) {
		return fmt.Errorf("crowdWithin needs n and radius of at least 1, got %d and %d", c.N, c.Radius)
	}
	for d, v := range w.TargetLifeAbovePct {
		if !attackDifficulty[d] {
			return fmt.Errorf("targetLifeAbovePct: unknown difficulty %q (normal, nightmare, hell)", d)
		}
		if v < 0 || v > 100 {
			return fmt.Errorf("targetLifeAbovePct %s: %d is out of 0..100", d, v)
		}
	}
	if w.MaxCastsPerTarget != nil && *w.MaxCastsPerTarget < 0 {
		return fmt.Errorf("maxCastsPerTarget %d is negative", *w.MaxCastsPerTarget)
	}
	return nil
}

// TargetOK says whether a target of this kind passes TargetIs.
func (w AttackWhen) TargetOK(boss, elite bool) bool {
	if len(w.TargetIs) == 0 {
		return true
	}
	for _, k := range w.TargetIs {
		if (k == "boss" && boss) || (k == "elite" && (elite || boss)) {
			return true
		}
	}
	return false
}

// LifeAbove is the life floor for the difficulty name ("normal", "nightmare", "hell"); ok is false when the row has
// none for it and the caller keeps its own number.
func (w AttackWhen) LifeAbove(difficulty string) (pct int, ok bool) {
	pct, ok = w.TargetLifeAbovePct[difficulty]
	return
}

// CrowdOK says whether a crowd of n hostiles satisfies CrowdWithin (the caller counts within the row's Radius).
func (w AttackWhen) CrowdOK(n int) bool { return w.CrowdWithin == nil || n >= w.CrowdWithin.N }
