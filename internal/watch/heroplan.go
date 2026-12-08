package watch

import (
	"strings"

	"d2lod-bot/internal/plandata"
)

// HeroPlan is the additive plan block of /api/hero (docs/design/ui-inspiration-decisions-2026-12-06.md item 5): the
// player-facing build name from the catalogue, one line of play style and the proof line. Style and proof are empty when
// the catalogue has nothing true to say; the header chip hides the plan when the whole block is absent.
type HeroPlan struct {
	Name  string `json:"name"`
	Style string `json:"style"`
	Proof string `json:"proof"`
	// Facts is the plan's plain-words facts for the table the hero follows (the "You will see" lines among them); nil when
	// they cannot be built.
	Facts *plandata.Facts `json:"facts,omitempty"`
}

// SetPlanSource sets where /api/hero reads the plan table the hero follows (nil or "": no plan block).
func (h *Hub) SetPlanSource(f func() string) { h.mu.Lock(); h.planTable = f; h.mu.Unlock() }

// PlanForTable is the plan block of the catalogue build that owns the plan table (nil: unknown table). It is the one
// source for the header chip; when class is given it must match, so a table of another class never names the hero's plan.
func PlanForTable(table, class string) *HeroPlan {
	if table == "" {
		return nil
	}
	doc, err := plandata.Catalog()
	if err != nil {
		return nil
	}
	b, err := doc.BuildForTable(table)
	if err != nil || (class != "" && !strings.EqualFold(b.Class, class)) {
		return nil
	}
	hp := &HeroPlan{Name: b.Name, Style: b.PlayStyle, Proof: b.ProofLine()}
	if f, err := doc.Facts(b, table); err == nil {
		hp.Facts = f
	}
	return hp
}
