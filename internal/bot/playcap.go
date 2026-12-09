package bot

import (
	"context"

	"d2lod-bot/internal/d2"
)

// The play-time cap (ADR 0036 item 6, internal/playcap). The runner only asks the gate: the clock, the persistence and the
// player-action rule live there. Parked, the hero stops whatever it does at the next safe moment (the pause's rule, so a
// fight or a trip is never cut), goes home and idles like the board's Idle mode: the town chores of the loop, nothing in the
// field, no stall watchdog. A quest that runs is not touched: its record stays accepted in the plan file and the board
// continues it after the player's next action (any accepted tap on the dashboard releases the gate). A measured run wires
// no gate.

// PlayCapGate is the cap as the loop sees it. Tick adds play time while active (the player's own pause is not play time) and
// reports whether the hero is parked.
type PlayCapGate interface {
	Tick(active bool) bool
}

// SetPlayCap installs the gate. Nil: no cap (the default, and every measured run).
func (r *Runner) SetPlayCap(g PlayCapGate) {
	if g == nil {
		r.playCap.Store(nil)
		return
	}
	r.playCap.Store(&g)
}

// playCapStep runs right after the player's pause in runGoal. parked says the tick belongs to the cap (runGoal returns ok as
// it is, like the idle goal returns rest's answer); false: the goal goes on as usual.
func (r *Runner) playCapStep(ctx context.Context, snap *d2.Snapshot, c control) (ok, parked bool) {
	gp := r.playCap.Load()
	if gp == nil || snap == nil || snap.Player == nil {
		return false, false
	}
	r.mu.Lock()
	pausing := r.plp.want
	r.mu.Unlock()
	if !(*gp).Tick(!c.paused && !pausing) {
		if r.capParked.Swap(false) {
			r.parkedBoard.Store(false) // the board clears it only on its own ticks; a level or farm goal never does
		}
		return false, false
	}
	if !snap.Player.InTown() {
		if r.d.Town == nil {
			return false, false
		}
		if _, ok, why := r.safeMoment(snap); !ok {
			r.boardNote("playcap", "play-time cap: waiting for a safe moment to go home: "+why)
			return false, false
		}
	}
	r.boardNote("playcap", "play-time cap reached: the hero idles in town until you act")
	r.capParked.Store(true)
	r.parkedBoard.Store(true)
	ok = r.rest(ctx, snap, c)
	if snap.Player.InTown() {
		r.setState(StateInTown, "Parked: waiting for you")
	}
	return ok, true
}
