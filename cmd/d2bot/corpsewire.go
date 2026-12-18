package main

import (
	"context"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/env"
)

// corpseAPI is the part of the d2d client the corpse click uses (a fake in the test).
type corpseAPI interface {
	Corpses(ctx context.Context) (d2dctl.List[d2dctl.Corpse], error)
	CorpseInteract(ctx context.Context, i int) error
}

// d2dCorpse is the bot's corpse click on the d2d backend: "debug corpses" lists the player's corpses of the game and
// "cmd interact -3000-i" takes number i (V: docs/d2d-town.md). A corpse the hero left in the field is moved to town by the
// next game (V d2d, docs/d2d-spike.md), where the bot takes it first thing.
type d2dCorpse struct{ c corpseAPI }

// corpseClock times the settle wait. Under lockstep the game moves only when Sleep steps it, so a wall wait saw a frozen body
// in 192 of 192 town pickups (fable review D, GK 6150-6152). It is the env clock of the run (virtual under lockstep); the backend sets it next to the d2dCorpse it builds
// (d2dbackend.go is not in this card's owns: the one-line patch is in the card result). Unset it is the game-time wall clock.
var corpseClock env.Clock = env.RealClock{}

// corpseSettle: how long and how often the corpse list is read again after a click to see whether the body was taken. The click
// is accepted before the body is gone (U: the game needs the walk to the body and a few frames).
const (
	corpseSettleWait = 2 * time.Second
	corpseSettlePoll = 250 * time.Millisecond
)

// TakeCorpse clicks the first corpse that carries items and lies in area (0: any level). found is true only when the body was
// taken: the click was accepted AND the corpse list then shows no corpse with items in that area, or fewer items on it than
// before. A listed corpse whose click did not land returns false, so the caller counts a failed try instead of a success
// (gearB 2026-12-17: 0 of 34 field and 1 of 42 town pickups worked while every click reported found).
func (a d2dCorpse) TakeCorpse(ctx context.Context, area int) (bool, error) {
	l, err := a.c.Corpses(ctx)
	if err != nil {
		return false, err
	}
	for i, c := range l.Items {
		if c.Items <= 0 || (area > 0 && c.Level != area) {
			continue
		}
		if err := a.c.CorpseInteract(ctx, i); err != nil {
			return false, err
		}
		deadline := corpseClock.Now().Add(corpseSettleWait)
		for {
			if taken(a.c, ctx, area, c.Items) {
				return true, nil
			}
			if !corpseClock.Now().Before(deadline) || ctx.Err() != nil {
				return false, nil
			}
			corpseClock.Sleep(corpseSettlePoll)
		}
	}
	return false, nil
}

// taken reports whether no corpse in area carries as many items as the one clicked did.
func taken(c corpseAPI, ctx context.Context, area, before int) bool {
	l, err := c.Corpses(ctx)
	if err != nil {
		return false
	}
	for _, x := range l.Items {
		if x.Items >= before && x.Items > 0 && (area <= 0 || x.Level == area) {
			return false
		}
	}
	return true
}
