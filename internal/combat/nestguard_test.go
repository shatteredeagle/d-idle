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
	depth    int // walks running now (each is inside one fight or one safety action)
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
				at := h.s.Now().Sub(start)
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
					firstAttack = at
				}
			}
			t.Logf("max nested walks %d, yields %d, first attack after %v, attacks %d", nm.maxDepth, nm.yields, firstAttack, h.s.casts+h.s.melee)
			if nm.maxDepth > 1 {
				t.Fatalf("walks nested %d deep, want at most 1", nm.maxDepth)
			}
			if nm.yields != 0 {
				t.Fatalf("the retreat walk yielded %d times, want none", nm.yields)
			}
			if firstAttack < 0 || firstAttack > 3*time.Second {
				t.Fatalf("first attack after %v, want within 3 s", firstAttack)
			}
		})
	}
}

// A fight may yield into one nested fight (a walk of the fight stalls on its pack) that never retreats; a third level, and any
// Clear or Kill while a retreat step walks, is refused at once and counted.
func TestNestedFightDepthIsBounded(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := newHarness(t)
		h.s.class = class
		h.s.addMon(10, clsFallen, 140, 100, 400, 1, 0) // far and still: the fight walks to it
		var maxDepth int
		var killErr error
		var tried1, tried2 bool
		hook := func() {
			d := h.f.FightDepth()
			maxDepth = max(maxDepth, d)
			switch {
			case d == 1 && !tried1:
				tried1 = true
				_, _ = h.f.Clear(context.Background(), ClearOpts{Timeout: time.Second, Yield: true})
			case d == 2 && !tried2:
				tried2 = true
				if r, err := h.f.Clear(context.Background(), ClearOpts{Timeout: time.Second}); err != nil || r.Elapsed != 0 {
					t.Errorf("%v: third level Clear = %+v, %v; want an empty result at once", class, r, err)
				}
				// a walk's hand-over at the limit gets the sentinel, not an empty success (card nestedclear)
				if _, err := h.f.Clear(context.Background(), ClearOpts{Timeout: time.Second, Yield: true}); !errors.Is(err, ErrNestedRefused) {
					t.Errorf("%v: yield Clear at the limit = %v, want ErrNestedRefused", class, err)
				}
				killErr = h.f.Kill(context.Background(), 10)
			}
		}
		h.f.mv = &hookMover{Mover: h.s, hook: hook}
		_, _ = h.f.Clear(context.Background(), ClearOpts{Timeout: 8 * time.Second})
		if maxDepth != 2 {
			t.Fatalf("%v: deepest fight = %d, want 2", class, maxDepth)
		}
		if !errors.Is(killErr, ErrTargetGaveUp) {
			t.Fatalf("%v: third level Kill = %v", class, killErr)
		}
		if n := h.f.NestRefusals(); n != 3 {
			t.Fatalf("%v: refusals = %d, want 3", class, n)
		}
		if h.f.FightDepth() != 0 {
			t.Fatalf("%v: depth after the fight = %d", class, h.f.FightDepth())
		}
		// a retreat step walks: no fight inside it, whatever the depth
		h.f.fightDepth.Store(1)
		h.f.retreating.Store(true)
		if r, err := h.f.Clear(context.Background(), ClearOpts{Timeout: time.Second}); err != nil || r.Elapsed != 0 || h.f.NestRefusals() != 4 {
			t.Fatalf("%v: Clear inside a retreat walk = %+v, %v, refusals %d", class, r, err, h.f.NestRefusals())
		}
	}
}

// A retreat step that does not move the hero pins it at once (not after pinMoves) and blocks the next retreat for
// combat.crowdFailSec; the step walks under a deadline of combat.crowdStepSec and may not yield. After the window the
// retreat is offered again.
func TestFailedRetreatCountsAtOnce(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := newHarness(t)
		wallPack(h, class)
		var gotDeadline time.Duration
		var noYield bool
		h.f.mv = &deadlineMover{Mover: h.s, s: h.s, got: &gotDeadline, noYield: &noYield}
		snap, _ := h.s.snapshot()
		if a := h.f.Safety(snap); a != CrowdRetreat {
			t.Fatalf("%v: first verdict %v, want crowd-retreat", class, a)
		}
		if err := h.f.Act(context.Background(), CrowdRetreat); err != nil {
			t.Fatalf("%v: %v", class, err)
		}
		if !noYield || gotDeadline <= 0 || gotDeadline > time.Duration(h.f.tune().CrowdStepSec)*time.Second {
			t.Fatalf("%v: walk noYield=%v deadline=%v", class, noYield, gotDeadline)
		}
		if h.f.mayEvade() {
			t.Fatalf("%v: one failed retreat must pin at once", class)
		}
		snap, _ = h.s.snapshot()
		if a := h.f.Safety(snap); a == CrowdRetreat {
			t.Fatalf("%v: retreat offered again right after a failed one", class)
		}
		h.s.advance(pinHold + time.Second)
		snap, _ = h.s.snapshot()
		if a := h.f.Safety(snap); a != CrowdRetreat {
			t.Fatalf("%v: after the window %v, want crowd-retreat again", class, a)
		}
	}
}

// deadlineMover records the context of a walk and burns the time the walk was allowed, without moving the hero.
type deadlineMover struct {
	Mover
	s       *sim
	got     *time.Duration
	noYield *bool
}

func (m *deadlineMover) GoTo(ctx context.Context, p input.Point) error {
	*m.noYield = input.NoYield(ctx)
	if dl, ok := ctx.Deadline(); ok {
		*m.got = time.Until(dl)
	}
	m.s.Sleep(2 * time.Second)
	return errNestStuck
}

// With a failed retreat in the last seconds and a potion ready, the potion comes before another retreat (a hero at 41
// percent was told to retreat again with the belt full: "not drinking because chose crowd-retreat first"); with the
// potion on cooldown the verdict is not a retreat either, the hero fights.
func TestDrinkBeforeSecondRetreat(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := newHarness(t)
		wallPack(h, class)
		h.s.stock(itHP1, 0, 3)
		h.s.healAmount = 40
		h.f.retreatFailAt.Store(h.s.Now().UnixNano())
		snap, _ := h.s.snapshot()
		if a := h.f.Safety(snap); a != DrinkLife {
			t.Fatalf("%v: verdict after a failed retreat with a potion ready = %v, want drink-life", class, a)
		}
	}
}

func TestNoRetreatWhilePotionCoolsAfterFailure(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := newHarness(t)
		wallPack(h, class)
		h.s.stock(itHP1, 0, 3)
		h.f.noteDrunk(PotionHealing, 1, class) // just drunk: the potion gap holds
		h.f.retreatFailAt.Store(h.s.Now().UnixNano())
		snap, _ := h.s.snapshot()
		if a := h.f.Safety(snap); a == CrowdRetreat {
			t.Fatalf("%v: retreat offered again after a failed one with the potion cooling", class)
		}
	}
}

// hookMover runs hook before every walk, outside the sim's lock.
type hookMover struct {
	Mover
	hook func()
}

func (m *hookMover) GoTo(ctx context.Context, p input.Point) error {
	m.hook()
	return m.Mover.GoTo(ctx, p)
}
