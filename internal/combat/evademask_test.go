package combat

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// maskMover records whether the walk of an evasive step carried the mask a navigator reads (input.Evasive) and, like the
// navigator, calls the town-trip and refill hooks only when it does not.
type maskMover struct {
	Mover
	walks, masked, portals, refills int
}

func (m *maskMover) GoTo(ctx context.Context, p input.Point) error {
	m.walks++
	if input.Evasive(ctx) {
		m.masked++
		return nil
	}
	m.portals++
	m.refills++
	return nil
}

// Every evasive step (bounded or not) walks under the mask: the mover sees zero town trips and refills, two classes.
func TestEvasiveStepsRunMasked(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, bounded := range []bool{false, true} {
			h := newHarness(t)
			h.s.class = class
			mm := &maskMover{Mover: h.s}
			h.f.mv = mm
			from := input.Point{X: 100, Y: 100}
			if err := h.f.evadeN(context.Background(), from, input.Point{X: 110, Y: 100}, bounded); err != nil {
				t.Fatalf("%v bounded=%v: %v", class, bounded, err)
			}
			if mm.walks != 1 || mm.masked != 1 || mm.portals != 0 || mm.refills != 0 {
				t.Fatalf("%v bounded=%v: walks %d masked %d portals %d refills %d", class, bounded, mm.walks, mm.masked, mm.portals, mm.refills)
			}
		}
	}
}

func TestEvasiveMarkIsOffByDefault(t *testing.T) {
	if input.Evasive(context.Background()) || !input.Evasive(evasiveCtx(context.Background())) {
		t.Fatal("mask must be set by evasiveCtx only")
	}
}
