package main

import (
	"context"
	"errors"
	"sync"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/questmem"
	"d2lod-bot/internal/watch"
)

// The free Akara respec on the real bot (docs/design/respec-2026-11-30.md section 13). The town chore lives in
// internal/bot; this file builds its RespecDeps. The live Akara adapter (click recipe, confirm menu, memory read-back)
// is NOT built (UNVERIFIED, needs a live drill), so notLiveAkara fails at the first stage and the chore gives up with a
// Needs-you row instead of acting.

var errRespecNotLive = errors.New("respec: not implemented: needs live drill")

// notLiveAkara is the Respecer used until the live adapter exists; every stage reports errRespecNotLive.
type notLiveAkara struct{}

func (notLiveAkara) GoToAkara(context.Context) error      { return errRespecNotLive }
func (notLiveAkara) PickRespecLine(context.Context) error { return errRespecNotLive }
func (notLiveAkara) Confirm(context.Context) error        { return errRespecNotLive }
func (notLiveAkara) ReadBack(context.Context) (bot.RespecReadback, error) {
	return bot.RespecReadback{}, errRespecNotLive
}
func (notLiveAkara) Spend(context.Context, *leveler.Build) error { return errRespecNotLive }
func (notLiveAkara) Rebind(context.Context) error                { return errRespecNotLive }

// respecAsks is the Needs-you list of the respec chore: one row per title, kept until the process ends.
var respecAsks struct {
	mu   sync.Mutex
	rows []watch.GlanceNeed
}

func addRespecAsk(title, detail string) {
	respecAsks.mu.Lock()
	defer respecAsks.mu.Unlock()
	for _, n := range respecAsks.rows {
		if n.Text == title {
			return
		}
	}
	respecAsks.rows = append(respecAsks.rows, watch.GlanceNeed{ID: "respec:" + title, Kind: "respec", Sev: "info",
		Text: title, Sub: detail, Actions: []watch.GlanceVerb{}})
}

func init() {
	glanceExtra = append(glanceExtra, func(src *watch.GlanceSources, _ glanceDeps) {
		prev := src.Needs
		src.Needs = func() []watch.GlanceNeed {
			var out []watch.GlanceNeed
			if prev != nil {
				out = prev()
			}
			respecAsks.mu.Lock()
			defer respecAsks.mu.Unlock()
			return append(out, respecAsks.rows...)
		}
	})
}

// hasRespecRow says whether the build has a respec step that may act (an enabled row with a target table).
func hasRespecRow(b *leveler.Build) bool {
	if b == nil {
		return false
	}
	for _, s := range b.RespecSteps {
		if s.Enabled && s.To != "" {
			return true
		}
	}
	return false
}

// respecTokenFunc reads quest word 41 through the reader's verified progress path (the same read as
// d2.Reader.ReadRespecToken). probe is the optional fourth-menu-line fallback; nil leaves an unknown word unknown, which
// the chore treats as closed.
func respecTokenFunc(prog func() (*d2.PlayerProgress, error), probe d2.RespecLineProbe) func(int) (d2.RespecToken, error) {
	return func(diff int) (d2.RespecToken, error) {
		p, err := prog()
		if err != nil {
			return d2.ResolveRespecToken(d2.TokenUnknown, probe), err
		}
		return d2.ResolveRespecToken(p.RespecToken(diff), probe), nil
	}
}

// buildRespecDeps assembles the chore wiring; nil when the hero has no locked build with an enabled respec row or a
// part is missing (builds without a row keep Deps.Respec nil). akara is the live adapter, notLiveAkara until then.
func buildRespecDeps(st *points.Store, load func(string) (*leveler.Build, error), token func(int) (d2.RespecToken, error), akara bot.Respecer) *bot.RespecDeps {
	return buildRespecDepsFor(st, load, token, akara, false, true)
}

// buildRespecDepsFor is buildRespecDeps with the knobs: planSwitch wires the chore for the player's plan switch even when the
// locked build has no respec row, and driver says whether the plan's own steps may also run (respec.driver).
func buildRespecDepsFor(st *points.Store, load func(string) (*leveler.Build, error), token func(int) (d2.RespecToken, error), akara bot.Respecer, planSwitch, driver bool) *bot.RespecDeps {
	if st == nil || load == nil || token == nil || akara == nil {
		return nil
	}
	source := func() (*leveler.Build, error) {
		s := st.Get()
		if !s.Locked || s.Build == "" {
			return nil, nil
		}
		return load(s.Build)
	}
	b, err := source()
	if !planSwitch && (err != nil || !hasRespecRow(b)) {
		return nil
	}
	return &bot.RespecDeps{Store: st, Source: source, Load: load, Token: token, Akara: akara, Ask: addRespecAsk, NoPlanSteps: !driver}
}

// wireRespec installs the chore on the runner. Only the memory backend has a token reader today; the d2d backend keeps
// the chore inert. The build is read once here, so a build locked later takes effect at the next start.
func wireRespec(r *bot.Runner, d *points.Desk, e *env.Env) {
	if r == nil || d == nil || e == nil || !respecDriverOn(e) { // dark knob respec.driver (default 0): nothing wired, nothing clicked
		return
	}
	rd, ok := e.Read.(*d2.Reader)
	if !ok || rd == nil {
		return
	}
	load := func(n string) (*leveler.Build, error) { return leveler.LoadBuild(n, "") }
	r.SetRespec(buildRespecDeps(d.Store(), load, respecTokenFunc(questmem.New(rd).Progress, nil), notLiveAkara{}))
}
