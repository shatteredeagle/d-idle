package main

import (
	"context"
	"fmt"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/bot"
)

// The boss.Stager of the adapter (docs/boss-staging.md): the staging portal and the retreat trip of an encounter row.

// stageTown is the part of the Townsman the retreat trip uses (townAdapter, d2dTown).
type stageTown interface {
	ToTown(ctx context.Context) error
	Chores(ctx context.Context, p bot.ChorePlan) (bot.ChoreReport, error)
	BackToField(ctx context.Context, level int) error
}

// stageKit is what the Stager needs. A game without a kit gets plain bossActs, which has no Stager: the encounter row
// stays inert and the fight is today's.
type stageKit struct {
	cast func(ctx context.Context) error // cast a town portal and stay (town.OpenPortal; d2d: the fighter's own cast)
	town stageTown
	// here reads the level the hero stands in and the antidotes it holds (belt and pack).
	here func() (area, antidotes int, err error)

	area, antidotes int // taken when the portal was opened: the trip returns there and refills to it
}

func (g *bossGame) stageKitOf() *stageKit {
	if g.e != nil && g.e.Tune.Boss.Retreat == 0 { // knob boss.retreat off: plain bossActs, the encounter rows stay inert
		return nil
	}
	if g.stage == nil || g.stage.cast == nil || g.stage.town == nil {
		return nil
	}
	if g.stage.here == nil {
		g.stage.here = func() (int, int, error) {
			s, err := g.e.Snapshot()
			if err != nil || s.Player == nil {
				return 0, 0, fmt.Errorf("boss stage: no player: %v", err)
			}
			return s.Player.Area, g.f.AntidotesHeld(s), nil
		}
	}
	return g.stage
}

// stagedActs is bossActs with the Stager.
type stagedActs struct {
	bossActs
	k *stageKit
}

var _ boss.Stager = stagedActs{}

// OpenPortal casts the portal and notes the level and the antidote kit to restore.
func (a stagedActs) OpenPortal(ctx context.Context) error {
	area, anti, err := a.k.here()
	if err != nil {
		return err
	}
	if err := a.k.cast(ctx); err != nil {
		return err
	}
	a.k.area, a.k.antidotes = area, anti
	return nil
}

// PortalTrip enters the standing portal, heals and refills potions and antidotes in town, and returns through the portal
// to the same spot. The refill is the potion and antidote kit only: no sell, repair or stash on a fight's clock. A failed
// chore still ends in the way back (the trip count caps the loop); a failed way back is an error the runner notes.
func (a stagedActs) PortalTrip(ctx context.Context) error {
	if a.k.area == 0 {
		return fmt.Errorf("boss stage: no portal was opened")
	}
	if err := a.k.town.ToTown(ctx); err != nil {
		return fmt.Errorf("boss stage trip: to town: %w", err)
	}
	rep, err := a.k.town.Chores(ctx, bot.ChorePlan{Reason: "boss stage retreat", Heal: true, Potions: true, Antidotes: a.k.antidotes})
	if err != nil {
		a.g.e.Log.Warn("boss stage trip: chores", "err", err, "skipped", rep.Skipped)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := a.k.town.BackToField(ctx, a.k.area); err != nil {
		return fmt.Errorf("boss stage trip: back to level %d: %w", a.k.area, err)
	}
	return nil
}
