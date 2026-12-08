package bot

import (
	"context"
	"time"
)

// Watched field pause (knob bot.fieldPauseWatch). The guard only runs while an action runs (runAction); the loop's own
// waits between actions (the pause after a refused or failed step, a gate, a retry) used to sleep blind. Under the
// lockstep clock that sleep steps the game, so the monsters keep hitting while nobody reads life. V earned Paladin,
// seed 2601, 2026-12-06: clvl 7 in Stony Field, the Blood Raven travel step refused (too_weak) every board tick and
// each refusal paused 15 s; life went from 83 % to 0 inside one such pause with 9 hostiles near and 8 healing potions
// in the belt, none drunk (autopsy: "56 s in the field, 0 s under the drink line").

// pauseSlice is the slice of a loop pause: a cancelled ctx, a control change or (watched) a hazard is noticed this fast.
const pauseSlice = 100 * time.Millisecond

// waitIn sleeps d in slices. When the pause is watched (fieldWatch), each slice reads the game and runs the safety check
// like the guard does during an action: a portal or chicken at once, a drink at most once per combat.potionGapMs (the
// caller asked the check just before the pause). With breakOnHostile the wait ends as soon as a hostile is within the
// fight radius, after at least one slice so a lockstep clock always advances. The read does not feed the observer: the
// pause changes nothing the loop's own facts depend on.
func (r *Runner) waitIn(ctx context.Context, d time.Duration, breakOnHostile bool) {
	watch := r.fieldWatch()
	lastDrink := r.e.Clock.Now()
	gap := time.Duration(r.e.Tune.Combat.PotionGapMs) * time.Millisecond
	for d > 0 && ctx.Err() == nil {
		s := min(d, pauseSlice)
		r.e.Clock.Sleep(s)
		d -= s
		if !watch || ctx.Err() != nil {
			continue
		}
		snap, err := r.d.Snapshot()
		if err != nil || snap == nil || snap.Player == nil || isDead(snap.Player) {
			return // nothing to watch (menus, a lost game, a dead hero): the next step handles it
		}
		if snap.Player.InTown() {
			watch = false // a town pause stays a plain sleep
			continue
		}
		if a := r.d.Fighter.Safety(snap); a != SafetyNone {
			drink := a == SafetyDrinkLife || a == SafetyDrinkMana || a == SafetyDrinkRejuv
			if now := r.e.Clock.Now(); !drink || now.Sub(lastDrink) >= gap {
				if drink {
					lastDrink = now
				}
				r.carryOut(ctx, a)
			}
		}
		if breakOnHostile && r.hostileNear(snap, r.e.Tune.Combat.FightRadius) > 0 {
			return
		}
	}
}

// fieldWatch says whether a loop pause starting now is watched: knob on, the hero in the field, no action running (its
// guard watches already), the game not frozen and the player not pausing the bot.
func (r *Runner) fieldWatch() bool {
	if r.e.Tune.Bot.FieldPauseWatch == 0 {
		return false
	}
	r.mu.Lock()
	acting, frozen := r.cancelAct != nil, r.frz.on
	r.mu.Unlock()
	if acting || frozen || r.control().paused {
		return false
	}
	s := r.latest()
	return s != nil && !s.Player.InTown()
}
