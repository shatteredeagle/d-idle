package combat

import (
	"context"
	"errors"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// nestMover behaves like the navigator against a wall of monsters (Neo incident 2026-12-05, docs/probes/nest-fight-2026-12-05.md):
// the hero does not move, the stuck timer fires every 2 s and, unless the walk is bounded (input.NoYield), the Yield hook
// runs a combat clear, up to maxYields per walk. The 15 s safety context is modelled as a limit on the sim clock.
type nestMover struct {
	Mover
	f        *Fighter
	s        *sim
	limit    time.Time // the safety context dies here (sim clock)
	cancel   context.CancelFunc
	depth    int       // walks running now (each is inside one fight or one safety action)
	maxDepth int
	yields   int
	walks    int
}

var errNestStuck = errors.New("nav: stuck")

func (m *nestMover) GoTo(ctx context.Context, p input.Point) error {
	m.walks++
	m.depth++
	m.maxDepth = max(m.maxDepth, m.depth)
	defer func() { m.depth-- }()
	for y := 0; ; {
		m.s.Sleep(2 * time.Second) // the nav stuck timer
		if input.NoYield(ctx) {
			return errNestStuck // a bounded walk ends at the first stuck check
		}
		if !m.s.Now().Before(m.limit) {
			m.cancel()
			return context.DeadlineExceeded
		}
		if y >= 4 { // maxYields per walk
			return errNestStuck
		}
		y++
		m.yields++
		if _, err := m.f.Clear(ctx, ClearOpts{Radius: 12, Timeout: 20 * time.Second, Yield: true}); err != nil {
			return err
		}
	}
}

// wallPack puts eight hostiles within melee reach of a hero at 41 percent life with no potion and no portal.
func wallPack(h *harness, class d2.Class) {
	h.s.class = class
	h.s.noTP = true
	h.s.life = 41
	h.s.healAmount = 0
	for i := 0; i < 8; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 100+float64(i%4)-1.5, 100+float64(i/4)*2-1, 4000, 0.05, 0)
	}
}

// The old code nested a fight inside the retreat walk, six deep, and the hero never swung until the 15 s context died.
func TestRetreatWalkDoesNotNestAFight(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			h := newHarness(t)
			wallPack(h, class)
			nm := &nestMover{Mover: h.s, f: h.f, s: h.s}
			h.f.mv = nm
			start := h.s.Now()
			var firstAttack time.Duration = -1
			for it := 0; it < 60 && !h.s.left && h.s.Now().Sub(start) < 12*time.Second && !h.s.dead; it++ {
				snap, _ := h.s.snapshot()
				if a := h.f.Safety(snap); a != SafetyNone {
					// like carryOut: a safety action runs under its own 15 s context
					var sctx context.Context
					sctx, nm.cancel = context.WithCancel(context.Background())
					nm.limit = h.s.Now().Add(15 * time.Second)
					_ = h.f.Act(sctx, a)
					nm.cancel()
				} else {
					_, _ = h.f.Clear(context.Background(), ClearOpts{Radius: 12, Timeout: time.Second})
				}
				if firstAttack < 0 && h.s.casts+h.s.melee > 0 {
					firstAttack = h.s.Now().Sub(start)
				}
			}
			t.Logf("max nested walks %d, yields %d, first attack after %v, attacks %d", nm.maxDepth, nm.yields, firstAttack, h.s.casts+h.s.melee)
			if nm.maxDepth > 1 {
				t.Fatalf("walks nested %d deep, want at most 1", nm.maxDepth)
			}
			if nm.yields != 0 {
				t.Fatalf("the retreat walk yielded %d times, want none", nm.yields)
			}
			if firstAttack < 0 || firstAttack > 3*time.Second+500*time.Millisecond {
				t.Fatalf("first attack after %v, want within 3 s", firstAttack)
			}
		})
	}
}
