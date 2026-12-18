package bot

import (
	"context"
	"errors"
	"time"

	"d2lod-bot/internal/d2"
)

// YieldDeps wires a bounded combat clear for nav.Navigator.Yield. The bot package does not import nav or combat.
type YieldDeps struct {
	Snapshot func() (*d2.Snapshot, error)
	// Friendly reports minions, mercenaries, pets and townspeople (combat.IsFriendly); they are never fought.
	Friendly func(*d2.Snapshot, d2.Unit) bool
	// Clear kills hostiles within radius of the player, giving up after timeout.
	Clear   func(ctx context.Context, radius int, timeout time.Duration) error
	Radius  int           // 0 = 12 subtiles
	Timeout time.Duration // 0 = 20s
	// StaleRounds ends the hand-over after this many rounds in a row without progress (a kill, or a fall in the life of
	// the hostiles in reach); 0 = yieldStaleRounds (knob bot.yieldStaleRounds).
	StaleRounds int
	// MaxRounds is the hard cap of one hand-over in rounds of Timeout; 0 = yieldMaxRounds (knob bot.yieldMaxRounds).
	MaxRounds int
	// Now is the clock of the refusal hold; nil = time.Now.
	Now func() time.Time
}

// Defaults of the hand-over when the wiring gives none: the numbers before card engagefix (2 stale rounds, 10 rounds).
const (
	yieldStaleRounds = 2
	yieldMaxRounds   = 10
	// yieldRefusedHold: after the fighter refused a hand-over (a fight already runs inside a fight) the hook does not
	// call it again for this long (card nestedclear: 544 refusals in one run, three within 4 ms).
	yieldRefusedHold = 2 * time.Second
)

// nestedRefused reports the combat sentinel for a refused nested fight without importing combat.
func nestedRefused(err error) bool {
	var r interface{ NestedRefused() bool }
	return errors.As(err, &r) && r.NestedRefused()
}

// remaining counts the living, non-friendly monsters within the clear radius of the player and adds up their life
// percent (100 when the game gave none), so a fight against one big monster that is losing life counts as progress.
func (d YieldDeps) remaining(s *d2.Snapshot) (n, life int) {
	for _, u := range s.Monsters {
		if !u.Alive() || u.Type != d2.TypeMonster || d.Friendly(s, u) {
			continue
		}
		dx, dy := float64(u.X-s.Player.X), float64(u.Y-s.Player.Y)
		if dx*dx+dy*dy <= float64(d.Radius*d.Radius) {
			n++
			pct := 100
			if u.Monster != nil && u.Monster.LifePct > 0 {
				pct = min(u.Monster.LifePct, 100)
			}
			life += pct
		}
	}
	return n, life
}

// PackYield returns the nav Yield hook: a short clear when a walk is stalled by a pack. It does nothing in town or
// when only friendlies are near. Combat results are not errors for the walk (nil = replan), except a cancelled ctx
// and any other Clear error (leave game, death, town portal), which ends the walk and propagates.
func PackYield(d YieldDeps) func(ctx context.Context, near []d2.Unit) error {
	if d.Radius <= 0 {
		d.Radius = 12
	}
	if d.Timeout <= 0 {
		d.Timeout = 20 * time.Second
	}
	if d.StaleRounds <= 0 {
		d.StaleRounds = yieldStaleRounds
	}
	if d.MaxRounds <= 0 {
		d.MaxRounds = yieldMaxRounds
	}
	now := d.Now
	if now == nil {
		now = time.Now
	}
	var heldUntil time.Time
	return func(ctx context.Context, near []d2.Unit) error {
		if now().Before(heldUntil) {
			return nil
		}
		snap, err := d.Snapshot()
		if err != nil || snap == nil || snap.Player == nil || snap.Player.InTown() {
			return nil
		}
		hostile := false
		for _, u := range near {
			if !d.Friendly(snap, u) {
				hostile = true
				break
			}
		}
		if !hostile {
			return nil
		}
		// One call is short on purpose (the unpinned guard needs to see a stuck character), but a pack is not done after
		// one: live d2play-20261108 had 48 of 108 big fights end at exactly the 4 s timeout with the rest of the pack
		// alive, and the walk then ran on ("kills two or three, then runs away"). Go on while hostiles stay in reach
		// and the pack keeps losing units or life; StaleRounds without either, or MaxRounds, end it (card engagefix:
		// a melee hero needs 1.6 s to land the first swing, so two dry 4 s rounds were common and 25 to 42 percent of
		// Paladin fights ended with the pack alive).
		last, lastLife := d.remaining(snap)
		stale := 0
		for round := 0; round < d.MaxRounds; round++ {
			err = d.Clear(ctx, d.Radius, d.Timeout)
			if cerr := ctx.Err(); cerr != nil {
				return cerr
			}
			if nestedRefused(err) {
				heldUntil = now().Add(yieldRefusedHold)
				return nil
			}
			if err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			s, serr := d.Snapshot()
			if serr != nil || s == nil || s.Player == nil || s.Player.InTown() {
				return nil
			}
			left, life := d.remaining(s)
			if left == 0 {
				return nil
			}
			if left >= last && life >= lastLife {
				if stale++; stale >= d.StaleRounds {
					return nil
				}
			} else {
				stale = 0
			}
			last, lastLife = left, life
		}
		return nil
	}
}
