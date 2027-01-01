package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

// bodyGame is the part of the d2d control client the body step uses (a test double stands in for it).
type bodyGame interface {
	Do(ctx context.Context, line string) (*d2dctl.Reply, error)
	Step(ctx context.Context, n int) (d2dctl.ClockInfo, error)
	State(ctx context.Context) (d2dctl.State, *d2dctl.Reply, error)
	Players(ctx context.Context) (d2dctl.List[d2dctl.Player], error)
	Corpses(ctx context.Context) (d2dctl.List[d2dctl.Corpse], error)
	Key(ctx context.Context, name string) error
}

const (
	bodyCellSlack = 6  // cells the hero may be from the declared death cell (a warp lands on the nearest walkable cell)
	bodyEscTries  = 6  // Escape presses while the death overlay is up
	bodyWaitSteps = 12 // step rounds of bodyStepFrames while waiting for the corpse or the respawn
	bodyFrames    = 10
	subPerCell    = 5 // V docs/d2d-probes.md: 5 subtiles per cell; the bot's death record holds subtiles
)

// killAtBody is pre.body: it checks the hero stands at the declared cell of the declared area, kills it with `debug die`
// (V docs/d2d-probes.md section 3), waits for the body to show in `debug corpses`, dismisses the death overlay with Escape
// until the hero stands in another area (town), writes the post-respawn setup verbs (the purse) and returns the death-log
// record built from the body the game reports. Every write is a ledgered SETUP line. U: the whole sequence is not run live.
func killAtBody(ctx context.Context, c bodyGame, b scenario.BodyPlan, ledger string) (scenario.CorpseSeed, error) {
	var seed scenario.CorpseSeed
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return seed, err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	do := func(line, reason string) error {
		l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line, Reason: reason}
		rep, err := c.Do(ctx, line)
		if rep != nil {
			l.Reply = rep.Rest
		}
		_ = enc.Encode(l)
		return err
	}
	own := func() (d2dctl.Player, error) {
		pl, err := c.Players(ctx)
		if err != nil || len(pl.Items) == 0 {
			return d2dctl.Player{}, fmt.Errorf("hero position not read: %v", err)
		}
		return pl.Items[0], nil
	}
	p, err := own()
	if err != nil {
		return seed, err
	}
	if p.Level < 0 {
		return seed, fmt.Errorf("the players reply has no level column: the area cannot be checked")
	}
	if p.Level != b.Area {
		return seed, fmt.Errorf("the hero is in area %d, the death area is %d", p.Level, b.Area)
	}
	if b.Cell != nil && (math.Abs(p.X-float64(b.Cell.X)) > bodyCellSlack || math.Abs(p.Y-float64(b.Cell.Y)) > bodyCellSlack) {
		return seed, fmt.Errorf("the hero stands at %.1f,%.1f, the death cell is %d,%d", p.X, p.Y, b.Cell.X, b.Cell.Y)
	}
	before, err := c.Corpses(ctx)
	if err != nil {
		return seed, fmt.Errorf("corpses: %w", err)
	}
	if err := do("debug die", fmt.Sprintf("SETUP: pre.body: kill the hero at %.1f,%.1f in area %d with its worn gear", p.X, p.Y, b.Area)); err != nil {
		return seed, err
	}
	var body d2dctl.Corpse
	found := false
	for i := 0; i < bodyWaitSteps && !found; i++ {
		if _, err := c.Step(ctx, bodyFrames); err != nil {
			return seed, err
		}
		if cs, err := c.Corpses(ctx); err == nil && len(cs.Items) > len(before.Items) {
			body, found = cs.Items[len(cs.Items)-1], true // the list is oldest first
		}
	}
	if !found {
		return seed, fmt.Errorf("no new body in `debug corpses` after the death")
	}
	if body.Items == 0 {
		return seed, fmt.Errorf("the body holds no items (nothing was worn)")
	}
	if b.Dead { // the bot starts on the death overlay; it respawns the hero itself (internal/bot pressContinue)
		return finishBody(ctx, c, b, body, enc)
	}
	respawned := false
	for i := 0; i < bodyEscTries && !respawned; i++ {
		if err := c.Key(ctx, "Escape"); err != nil {
			return seed, err
		}
		_ = enc.Encode(ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: "key Escape", Reason: "SETUP: pre.body: dismiss the death overlay (respawn)"})
		for j := 0; j < 3 && !respawned; j++ {
			if _, err := c.Step(ctx, bodyFrames); err != nil {
				return seed, err
			}
			if q, err := own(); err == nil && q.Level >= 0 && q.Level != b.Area {
				respawned = true
			}
		}
	}
	if !respawned {
		return seed, fmt.Errorf("the hero did not respawn after %d Escape presses", bodyEscTries)
	}
	if sv, _, err := c.State(ctx); err == nil && sv.GameMenuOpen() { // a second Escape opens the game menu (V docs/d2d-probes.md)
		_ = c.Key(ctx, "Escape")
		_, _ = c.Step(ctx, bodyFrames)
	}
	for _, v := range b.After {
		if err := do(v.Line, v.Reason); err != nil {
			return seed, err
		}
		if _, err := c.Step(ctx, 2); err != nil {
			return seed, err
		}
	}
	return finishBody(ctx, c, b, body, enc)
}

// finishBody builds the death-log record from the body the game reports.
func finishBody(ctx context.Context, c bodyGame, b scenario.BodyPlan, body d2dctl.Corpse, enc *json.Encoder) (scenario.CorpseSeed, error) {
	level := 0
	if sv, _, err := c.State(ctx); err == nil {
		level = sv.Level
	}
	seed := b.Seed(int(math.Round(body.X*subPerCell)), int(math.Round(body.Y*subPerCell)), level)
	_ = enc.Encode(ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: "body", Reason: "READ-ONLY pre.body",
		Reply: fmt.Sprintf("body at cell %.1f,%.1f area %d, %d items; record subtile %d,%d", body.X, body.Y, body.Level, body.Items, seed.X, seed.Y)})
	return seed, nil
}
