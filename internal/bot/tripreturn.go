package bot

import (
	"context"
	"errors"
	"fmt"

	"d2lod-bot/internal/town"
)

// walkRefusedTooWeak: the walk was refused by a guard whose need is too_weak (level, gear). Taking the portal after that
// only puts the hero where the guard just said it must not be (Amazon 6210: Andariel's room after ten emergency trips).
func walkRefusedTooWeak(err error) bool {
	var ref *Refused
	if errors.As(err, &ref) {
		return ref.Need == "too_weak"
	}
	return errors.Is(err, errAreaGated) && needOf("", err.Error()) == "too_weak"
}

// portalLandsBurned: the town portal leads to where the last scroll was read, not to the zone the trip returns to. When
// the two differ and the landing zone is not allowed or a stale pack stands there, the portal would drop it into the
// zone it is leaving ("wanted 6, in 9", holdout seeds 149 and 163).
func (r *Runner) portalLandsBurned(level int, redirected bool) bool {
	r.obMu.Lock()
	from := r.ob.portalFrom
	r.obMu.Unlock()
	if from != 0 && !r.d.Plan.IsTown(from) && r.stalePackArea(r.latest()) == from {
		// the pack the hero fled from still stands where the portal drops it (Questy bed 2026-11-26: four deaths at one spot in the
		// Dark Wood, each after a portal return to the Treehead pack): walk in from the other side
		return true
	}
	if level == 0 || from == 0 || from == level || r.d.Plan.IsTown(from) {
		return false
	}
	// redirected: the field gate sent the trip to another zone than the one it left (stale pack, kit, gear); the portal
	// drops the hero where it left, next to the pack that made it leave (V live 2026-11-24 20:32Z: Andariel's lair, 18
	// hostiles, dead in 11 s with the gate's "first field" 23 as the target)
	return redirected || (r.latest() != nil && r.areaAllowed(r.latest(), from) != "")
}

// returnToField is the trip's way back: BackToField, except that a portal that lands in a burned or barred zone is not
// taken; the hero walks from town to the wanted zone (waypoints and exits, like the corpse run) and only falls back to the
// portal when that walk fails.
func (r *Runner) returnToField(ctx context.Context, level int, redirected bool) error {
	if why := r.portalIntoGuard(level); why != "" {
		// The portal drops the hero into the guarded zone it left, which the route guard refuses for the kit it has now:
		// guardedExit would take it straight out again, 347 exits and 314 failures in one run (review fbrecover, finding 4).
		// No walk either: the walk is refused by the same guard. The trip ends and the planner picks a zone the hero may be in.
		r.e.Log.Info("back to field: the portal leads into a guarded zone the kit does not open, not taking it", "area", level, "name", r.areaName(level), "why", why)
		return r.refuse(fmt.Errorf("%w: %s (%d): route guard (%s)", errAreaGated, r.areaName(level), level, why))
	}
	if r.portalLandsBurned(level, redirected) {
		r.e.Log.Info("back to field: portal lands in a burned zone, walking instead", "area", level, "name", r.areaName(level))
		err := r.travelTo(ctx, level)
		if err == nil || ctx.Err() != nil {
			return err
		}
		if walkRefusedTooWeak(err) {
			r.e.Log.Info("back to field: walk refused too_weak, not taking the portal", "area", level, "name", r.areaName(level), "err", err)
			return err
		}
		r.e.Log.Warn("back to field: walk failed, taking the portal", "err", err)
	}
	err := r.d.Town.BackToField(ctx, level)
	if !errors.Is(err, town.ErrPortalStale) {
		return err
	}
	// The standing town portal leads to another level than the wanted one (a walk home left it open; Druid SXDR6283: six
	// stale landings, the last on Andariel's floor, card backfieldbot). Walk, never a portal. The refusal repeats only until
	// the walk puts the hero in the field: the next trip to town by portal records its own source again.
	r.e.Log.Info("back to field: the standing portal leads elsewhere, walking instead", "area", level, "name", r.areaName(level), "err", err)
	if terr := r.travelTo(ctx, level); terr != nil {
		if walkRefusedTooWeak(terr) {
			r.e.Log.Info("back to field: walk refused too_weak after a stale portal", "area", level, "name", r.areaName(level), "err", terr)
		}
		return terr
	}
	return nil
}

// portalIntoGuard says why the town portal must not be taken back to zone level ("" = fine): the zone is the one the
// portal leads to (the zone left) and the route guard refuses it now. The verdict is the entry one (areaGuardWhy): a hero
// in town has a full kit if it can ever have one, so a refusal here is not one that a thin mid-route kit would pass.
func (r *Runner) portalIntoGuard(level int) string {
	r.obMu.Lock()
	from := r.ob.portalFrom
	r.obMu.Unlock()
	s := r.latest()
	if level == 0 || from != level || r.d.Plan.IsTown(level) || s == nil || s.Player == nil {
		return ""
	}
	return r.areaGuardWhy(s, level)
}
