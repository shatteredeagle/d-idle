package combat

import (
	"context"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gclock"
	"d2lod-bot/internal/input"
)

// Card nestfight / pinfirst (docs/probes/nest-fight-2026-12-05.md, Neo incident): a crowd retreat walk that is stuck
// against the monsters yielded into a Clear, whose first tick chose the crowd retreat again, six levels deep; the hero never
// swung for 12 s. Three rules end it: a retreat walk never yields (input.WithNoYield) and is cut off after
// combat.crowdStepSec; a failed retreat counts at once and blocks the next one for combat.crowdFailSec (the potion and the
// fight come first); a Clear or Kill that starts while a fight runs on the same Fighter is refused.

// FightDepth is the number of fights running on this Fighter now (0 or 1; more would be a nested fight). Safe from any goroutine.
func (f *Fighter) FightDepth() int { return int(f.fightDepth.Load()) }

// NestRefusals counts the Clear and Kill calls refused because a fight was already running. Safe from any goroutine.
func (f *Fighter) NestRefusals() int64 { return f.nestRefused.Load() }

// refuseNested reports (and logs) that a fight is running already: the call returns at once, the running fight goes on.
func (f *Fighter) refuseNested(what string) bool {
	d := f.fightDepth.Load()
	if d <= 0 {
		return false
	}
	n := f.nestRefused.Add(1)
	f.info("combat: nested fight refused", "call", what, "depth", d, "refused", n, "retreating", f.retreating.Load())
	return true
}

// enterFight counts the fight in and logs its start with the depth; the returned func counts it out.
func (f *Fighter) enterFight(sp fightSpec) func() {
	d := f.fightDepth.Add(1)
	f.info("combat fight start", "depth", d, "yield", sp.yield, "noRetreat", sp.noRetreat)
	return func() { f.fightDepth.Add(-1) }
}

// safetyFor is Safety for a fight: a fight started while a retreat step walks never chooses the crowd retreat (it fights).
func (f *Fighter) safetyFor(sp fightSpec, snap *d2.Snapshot) SafetyAction {
	a := f.Safety(snap)
	if a == CrowdRetreat && sp.noRetreat {
		return SafetyNone
	}
	return a
}

// retreatFailedRecently reports a crowd retreat that went nowhere within combat.crowdFailSec.
func (f *Fighter) retreatFailedRecently() bool {
	at := f.retreatFailAt.Load()
	if at == 0 {
		return false
	}
	return f.now().Sub(time.Unix(0, at)) < time.Duration(f.tune().CrowdFailSec)*time.Second
}

// evadeBounded is evade for the crowd retreat step: the walk may not yield into a fight (input.WithNoYield), ends after
// combat.crowdStepSec, and a step that left the hero within pinRadius pins it at once (one no-op, not pinMoves) and is
// remembered for retreatFailedRecently.
func (f *Fighter) evadeBounded(ctx context.Context, from, to input.Point) error {
	f.retreating.Store(true)
	defer f.retreating.Store(false)
	return f.evadeN(ctx, from, to, true)
}

// boundedMove runs the walk of an evasive step: for a bounded step under its own deadline; hitting that deadline is the
// end of the step, not an error.
func (f *Fighter) boundedMove(ctx context.Context, to input.Point) error {
	step := time.Duration(max(f.tune().CrowdStepSec, 1)) * time.Second
	wctx, cancel := gclock.WithTimeout(input.WithNoYield(ctx), step)
	defer cancel()
	err := f.move(wctx, to)
	if err != nil && ctx.Err() == nil && wctx.Err() != nil {
		return nil
	}
	return err
}
