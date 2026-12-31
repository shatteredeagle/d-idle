package main

import (
	"context"
	"errors"
	"fmt"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/town"
)

// The boss.Stager of the adapter (docs/boss-staging.md): the staging portal and the retreat trip of an encounter row.

// stageTown is the part of the Townsman the retreat trip uses (townAdapter, d2dTown).
type stageTown interface {
	ToTown(ctx context.Context) error
	Chores(ctx context.Context, p bot.ChorePlan) (bot.ChoreReport, error)
	BackToField(ctx context.Context, level int) error
	WalkToField(ctx context.Context, level int) error // the stale-portal walk back (card portalstale)
}

// stageKit is what the Stager needs. A game without a kit gets plain bossActs, which has no Stager: the encounter row
// stays inert and the fight is today's.
type stageKit struct {
	cast func(ctx context.Context) error // cast a town portal and stay (town.OpenPortal; d2d: the fighter's own cast)
	town stageTown
	// here reads the level the hero stands in and the antidotes it holds (belt and pack).
	here func() (area, antidotes int, err error)

	// want, if set, is the antidote stock the row asks for now (boss.StockFor with the merc state); the trip refills to the larger.
	want func() int
	// feed hands the merc n antidotes from the belt (nil: the merc is not fed).
	feed func(ctx context.Context, n int) error

	area, antidotes int // taken when the portal was opened: the trip returns there and refills to it
}

func (g *bossGame) stageKitOf() *stageKit {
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
	if g.stage.want == nil {
		g.stage.want = func() int {
			s, err := g.e.Snapshot()
			if err != nil || s.Player == nil {
				return 0
			}
			v := g.viewOf(s)
			stock, _, ok := boss.StockFor(boss.NameAndariel, boss.Hero{Class: v.Class, Melee: v.Melee, Hardcore: v.Hardcore}, v.MercAlive)
			if !ok {
				return 0
			}
			return stock
		}
	}
	if g.stage.feed == nil {
		g.stage.feed = func(ctx context.Context, n int) error {
			if g.f.GiveMercAntidotes(n) == 0 {
				return fmt.Errorf("boss stage: merc not fed (no antidote or no verb)")
			}
			return nil
		}
	}
	return g.stage
}

// stagedActs is bossActs with the Stager.
type stagedActs struct {
	bossActs
	k *stageKit
}

var (
	_ boss.Stager     = stagedActs{}
	_ boss.MercFeeder = stagedActs{}
)

// OpenPortal casts the portal and notes the level and the antidote kit to restore.
func (a stagedActs) OpenPortal(ctx context.Context) error {
	area, anti, err := a.k.here()
	if err != nil {
		return err
	}
	if err := a.k.cast(combat.WithCause(ctx, combat.EmitterBoss, "boss-portal-open")); err != nil {
		return err
	}
	a.k.area, a.k.antidotes = area, anti
	if a.g.stagePortal != nil {
		a.g.stagePortal(true)
	}
	return nil
}

// PortalTrip enters the standing portal, heals and refills potions and antidotes in town, and returns through the portal
// to the same spot. The refill is the potion and antidote kit only: no sell, repair or stash on a fight's clock. A failed
// chore still ends in the way back (the trip count caps the loop); a failed way back is an error the runner notes.
func (a stagedActs) PortalTrip(ctx context.Context) error {
	if a.k.area == 0 {
		return fmt.Errorf("boss stage: no portal was opened")
	}
	a.g.noteTown("boss-portal-trip")
	if err := a.k.town.ToTown(combat.WithCause(ctx, combat.EmitterBoss, "boss-portal-trip")); err != nil {
		return fmt.Errorf("boss stage trip: to town: %w", err)
	}
	want := a.k.antidotes
	if a.k.want != nil {
		want = max(want, a.k.want()) // the row's carry count plus the merc share (cards stageonce, mercantidote)
	}
	rep, err := a.k.town.Chores(ctx, bot.ChorePlan{Reason: "boss stage retreat", Heal: true, Potions: true, Antidotes: want, StageCasts: 1})
	if err != nil {
		a.g.e.Log.Warn("boss stage trip: chores", "err", err, "skipped", rep.Skipped)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	err = a.k.town.BackToField(ctx, a.k.area)
	if errors.Is(err, town.ErrPortalStale) {
		err = a.k.town.WalkToField(ctx, a.k.area)
	}
	if err != nil {
		return fmt.Errorf("boss stage trip: back to level %d: %w", a.k.area, err)
	}
	return nil
}

// FeedMerc hands the merc its antidote share after the restock visit (card mercantidote). No feeder, no error.
func (a stagedActs) FeedMerc(ctx context.Context, n int) error {
	if a.k.feed == nil || n <= 0 {
		return nil
	}
	return a.k.feed(ctx, n)
}
