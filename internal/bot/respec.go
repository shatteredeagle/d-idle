package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

// The free Akara respec as a town chore (docs/design/respec-2026-11-30.md section 3). Everything that touches the
// game goes through Respecer, so this file is offline-testable; the live adapter is not built (UNVERIFIED, needs the
// lab, section 12 of the design). Gold respec: not built, bot-owned per-hero state only (D7).

// ErrNoRespecLine is returned by Respecer.PickRespecLine when Akara's fourth menu line is not there.
var ErrNoRespecLine = errors.New("bot: respec: Akara shows no respec line")

// Typed refusals of the reset stages (errors.Is). None of them spends the one-shot token.
var (
	// ErrRespecNoToken: the game (or the verb) says there is no open token in the active difficulty; nothing was reset.
	ErrRespecNoToken = errors.New("bot: respec: no token in the active difficulty")
	// ErrRespecWrongDifficulty: the step's difficulty is not the one the hero plays; never moved to another token (D2).
	ErrRespecWrongDifficulty = errors.New("bot: respec: the step belongs to another difficulty")
	// ErrRespecNotInTown: the hero is not in town (no Akara to walk to).
	ErrRespecNotInTown = errors.New("bot: respec: not in town")
	// ErrRespecGoldNotWired: a paid respec was ordered but no payer or token-free reset is wired; nothing was paid or reset.
	ErrRespecGoldNotWired = errors.New("bot: respec: the paid respec is not wired (no payer or no reset without the free token)")
	// ErrRespecNeedsVerb: a refund other than both can only be done through the fork verb and none is wired.
	ErrRespecNeedsVerb = errors.New("bot: respec: refund skills or stats needs the fork verb, which is not wired")
)

// RespecReadback is what the game shows after the confirm: base skills, unspent points and the token.
type RespecReadback struct {
	SkillsZero bool
	SkillPts   int
	StatPts    int
	Token      d2.RespecToken
}

// VerbRespecer is the fork's `debug respec [skills|stats|both]` verb (internal/d2dctl respec.go): the only way to a refund
// other than both (NOT game behaviour), the lab and test path, and the typed fallback when the dialog fails while the token is
// still open. A Respecer may also implement it. The scope is leveler.RefundBoth, RefundSkills or RefundStats.
type VerbRespecer interface {
	ResetByVerb(ctx context.Context, scope string) (RespecReadback, error)
}

// Respecer is the Akara sequence. Each method is one stage; the chore calls them in order and persists between them.
type Respecer interface {
	GoToAkara(ctx context.Context) error      // walk to Akara and open the dialog
	PickRespecLine(ctx context.Context) error // the line "Reset Stat/Skill Points"; ErrNoRespecLine when absent
	Confirm(ctx context.Context) error        // the confirm menu's "ok" line (V live 2026-12-04: header, ok, cancel; not Yes/No)
	ReadBack(ctx context.Context) (RespecReadback, error)
	Spend(ctx context.Context, table *leveler.Build) error // one uninterrupted pass toward table (stats for gear first)
	Rebind(ctx context.Context) error                      // hotkeys
}

// RespecDeps wires the chore. A nil Deps.Respec or any nil field below makes it inert.
type RespecDeps struct {
	Store *points.Store
	// Source returns the table the hero follows (the locked build); nil, nil when none.
	Source func() (*leveler.Build, error)
	Load   func(name string) (*leveler.Build, error)
	// Token reads quest word 41 of difficulty diff; unknown is treated as closed.
	Token func(diff int) (d2.RespecToken, error)
	Akara Respecer
	// Verb is the optional verb path (see VerbRespecer); nil means only the Akara dialog and only refund both.
	Verb VerbRespecer
	// PreferVerb runs the verb instead of the dialog even for refund both (lab and tests). The product default is the dialog.
	PreferVerb bool
	// Ask raises the Needs-you row (RespecAskText); nil falls back to the standing-refusal note.
	Ask func(title, detail string)
	// Expected is the unspent skill and stat points the reset should return for a refund scope (the model of design section 1);
	// nil skips the amount check (the token is still required).
	Expected func(s *d2.Snapshot, scope string) (skill, stat int, ok bool)
	// NoPlanSteps keeps the chore to the player's own plan switch (a stored intent with Kind set): the plan's `respec_steps`
	// are not looked at. Set when only respec.planSwitch is on, so respec.driver 0 still means no step ever runs.
	NoPlanSteps bool
	// PayGold takes the gold of a paid respec out of the stash once per order id (the fork's paygold verb, ADR 0029);
	// GoldReset is the reset that needs no free token. Both nil until the fork has them: a paid order then fails typed,
	// before any gold moves.
	PayGold   func(ctx context.Context, amount int, order string) error
	GoldReset func(ctx context.Context, order string) (RespecReadback, error)
}

const (
	respecBackoff     = 5 * time.Minute
	respecMaxBackoffs = 3
	respecBigMismatch = 5
)

var respecDifficulties = [...]string{"normal", "nightmare", "hell"}

type respecState struct {
	skipUntil time.Time
	backoffs  map[string]int  // per difficulty
	asked     map[string]bool // Needs-you raised, per difficulty
	held      bool            // a big read-back mismatch: no more action until restart
}

// respecStep runs after claimStep. acted: it did something this tick; hold: the hero must stay in town (a spend is
// unfinished), so the goal loop must not leave for the field.
func (r *Runner) respecStep(ctx context.Context, snap *d2.Snapshot, c control) (acted, hold bool) {
	d := r.d.Respec
	if d == nil || d.Store == nil || d.Source == nil || d.Akara == nil || d.Token == nil || d.Load == nil {
		return false, false
	}
	p := snap.Player
	if p == nil || !p.InTown() || c.paused || c.stopping || p.Life <= 0 || r.loop.respec.held {
		return false, false
	}
	now := r.e.Clock.Now()
	st := d.Store.Get()
	if st.RespecIntent != nil {
		return r.respecResume(ctx, snap, c, st)
	}
	if d.NoPlanSteps {
		return false, false
	}
	src, err := d.Source()
	if err != nil || src == nil || len(src.RespecSteps) == 0 {
		return false, false // no table, no respec row: inert (a second build)
	}
	diff := min(max(int(p.Difficulty), 0), 2)
	dname := respecDifficulties[diff]
	tok, _ := d.Token(diff) // an error reads unknown, which never opens

	// A token the player used by hand is done, not retried (review H1).
	for _, s := range src.RespecSteps {
		if s.Enabled && s.Difficulty == dname && st.FreeRespecs[dname] == "" && p.Level >= s.AtClvl && tok == d2.TokenUsed {
			if err := d.Store.CompleteRespec(dname, s.To, now); err == nil {
				r.e.Log.Info("respec: token used by hand, recorded done", "difficulty", dname, "table", s.To)
				return true, false
			}
		}
	}
	dec := src.NextRespec(leveler.RespecState{Clvl: p.Level, Difficulty: dname, TokenOpen: tok == d2.TokenOpen,
		Status: st.RespecStatus(), Locked: st.Locked, AutoSpend: !st.Paused})
	for _, m := range dec.Missed {
		if ch, _ := d.Store.MarkRespecMissed(m.Difficulty, now); ch {
			r.e.Log.Info("respec: missed, never go back", "difficulty", m.Difficulty)
		}
	}
	if !dec.Ask {
		delete(r.loop.respec.asked, dname)
	} else if dec.Due != nil && !r.loop.respec.asked[dname] { // once per difficulty until the cause is gone
		if r.loop.respec.asked == nil {
			r.loop.respec.asked = map[string]bool{}
		}
		r.loop.respec.asked[dname] = true
		title, detail := leveler.RespecAskText(*dec.Due, st.Locked, !st.Paused)
		r.respecAsk(title, detail)
	}
	if dec.Step == nil || now.Before(r.loop.respec.skipUntil) {
		return false, false
	}
	if p.Act > 2 { // no return ride from Act IV or V is verified (design 3.1): wait for a visit in Acts I to III
		r.noteStanding("free respec", "waits for a visit to Act I to III (Akara)")
		return false, false
	}
	in := points.RespecIntent{Difficulty: dec.Step.Difficulty, AtClvl: dec.Step.AtClvl, To: dec.Step.To, Table: src.Name}
	if err := d.Store.BeginRespec(in, now); err != nil {
		r.e.Log.Warn("respec: intent not written, nothing clicked", "err", err)
		return false, false
	}
	r.e.Log.Info("respec: start", "difficulty", in.Difficulty, "clvl", p.Level, "to", in.To)
	return r.respecReset(ctx, snap, c, in)
}

func (r *Runner) respecAsk(title, detail string) {
	if r.d.Respec.Ask != nil {
		r.d.Respec.Ask(title, detail)
		return
	}
	r.noteStanding(title, detail)
}

// respecResume handles a stored intent after a restart or a failed stage (design 3.3).
func (r *Runner) respecResume(ctx context.Context, snap *d2.Snapshot, c control, st points.Settings) (bool, bool) {
	d := r.d.Respec
	in := *st.RespecIntent
	diff := -1
	for i, n := range respecDifficulties {
		if n == in.Difficulty {
			diff = i
		}
	}
	if diff < 0 {
		return false, false
	}
	tok, _ := d.Token(diff)
	open, used := tok == d2.TokenOpen, tok == d2.TokenUsed
	if in.Kind == points.SpendGold { // a paid respec never touches the token: the phase alone says where it stopped
		open, used = in.Phase != points.PhaseSpend, false
	}
	switch points.ResumeRespec(&in, open, used) {
	case points.ResumeSpend:
		if in.Phase != points.PhaseSpend { // the reset was seen through the token but ResetDone did not land
			if _, err := d.Store.ResetDone(r.e.Clock.Now()); err != nil {
				return false, true
			}
		}
		return r.respecSpend(ctx, c, in)
	case points.ResumeRetry:
		if r.e.Clock.Now().Before(r.loop.respec.skipUntil) || snap.Player.Act > 2 {
			return false, false
		}
		return r.respecReset(ctx, snap, c, in)
	}
	return false, false // unknown token: ask again next tick
}

// respecScope is the refund scope of the stored intent: the step of the source table it came from (both when the table
// has gone or the key is absent).
func (r *Runner) respecScope(in points.RespecIntent) string {
	if in.Kind != "" { // the player's switch refunds everything, like the Akara line and the paid respec
		return leveler.RefundBoth
	}
	if src, err := r.d.Respec.Source(); err == nil && src != nil {
		for _, st := range src.RespecSteps {
			if st.Difficulty == in.Difficulty && st.To == in.To {
				return st.Refund
			}
		}
	}
	return leveler.RefundBoth
}

// respecDoReset runs one reset: the Akara dialog (product default, refund both only) or the fork verb (refund skills or stats,
// PreferVerb, or the typed fallback after a failed dialog stage while the token is still open). Typed refusals come back
// wrapped (errors.Is).
func (r *Runner) respecDoReset(ctx context.Context, scope string) (RespecReadback, error) {
	d := r.d.Respec
	verb := d.Verb
	if v, ok := d.Akara.(VerbRespecer); ok && verb == nil {
		verb = v
	}
	if scope != leveler.RefundBoth || d.PreferVerb {
		if verb == nil {
			return RespecReadback{}, ErrRespecNeedsVerb
		}
		return verb.ResetByVerb(ctx, scope)
	}
	dialog := func() (RespecReadback, error) {
		if err := d.Akara.GoToAkara(ctx); err != nil {
			return RespecReadback{}, err
		}
		if err := d.Akara.PickRespecLine(ctx); err != nil {
			return RespecReadback{}, err
		}
		if err := d.Akara.Confirm(ctx); err != nil {
			return RespecReadback{}, err
		}
		var rb RespecReadback
		var err error
		for range 3 { // the read-back, not the click, says it happened (design 3.2 step 4)
			if rb, err = d.Akara.ReadBack(ctx); err == nil && rb.Token == d2.TokenUsed {
				return rb, nil
			}
			r.e.Clock.Sleep(time.Second)
		}
		if err == nil {
			err = fmt.Errorf("respec read-back: token %s after Yes", rb.Token)
		}
		return rb, err
	}
	rb, err := dialog()
	if err == nil || verb == nil || errors.Is(err, ErrNoRespecLine) || errors.Is(err, ErrRespecNotInTown) || errors.Is(err, ErrRespecNoToken) {
		return rb, err
	}
	// The dialog failed. Fall back to the verb only when the read-back proves the token is still open: a used token means the
	// reset happened and the verb would refuse anyway.
	if cur, rerr := d.Akara.ReadBack(ctx); rerr != nil || cur.Token != d2.TokenOpen {
		return rb, err
	}
	r.e.Log.Warn("respec: the dialog failed with the token open, falling back to the verb", "err", err)
	return verb.ResetByVerb(ctx, leveler.RefundBoth)
}

// respecReset runs the reset: guards (town, difficulty), the reset itself, the read-back check. On success the intent moves to
// the spend phase.
func (r *Runner) respecReset(ctx context.Context, snap *d2.Snapshot, c control, in points.RespecIntent) (bool, bool) {
	d := r.d.Respec
	scope := r.respecScope(in)
	var rb RespecReadback
	var rerr error
	switch {
	case snap.Player == nil || !snap.Player.InTown():
		rerr = ErrRespecNotInTown
	case respecDifficulties[min(max(int(snap.Player.Difficulty), 0), 2)] != in.Difficulty:
		rerr = ErrRespecWrongDifficulty
	}
	ok := rerr == nil && r.do(ctx, c, StateInTown, "Resetting stat and skill points at Akara", sec(r.cfg.TownTimeoutSec), "respec reset", func(ctx context.Context) error {
		var err error
		if in.Kind == points.SpendGold {
			rb, err = r.respecPaidReset(ctx, in)
		} else {
			rb, err = r.respecDoReset(ctx, scope)
		}
		rerr = err
		return err
	})
	if rerr != nil && (errors.Is(rerr, ErrRespecNoToken) || errors.Is(rerr, ErrRespecWrongDifficulty) || errors.Is(rerr, ErrRespecNotInTown) || errors.Is(rerr, ErrRespecNeedsVerb) || errors.Is(rerr, ErrRespecGoldNotWired)) {
		// A typed refusal: nothing was reset and nothing is retried in a loop. The intent goes away (it is rewritten when the
		// chore is due again), the step is not burned, and the next try waits one backoff.
		_, _ = d.Store.ClearRespecIntent(r.e.Clock.Now())
		r.loop.respec.skipUntil = r.e.Clock.Now().Add(respecBackoff)
		r.e.Log.Info("respec: refused, nothing reset", "difficulty", in.Difficulty, "why", rerr.Error())
		if in.Kind != "" { // the player ordered it: say plainly that nothing happened (never a silent no-op)
			r.respecAsk("Plan switch did not start", "The respec for the new plan was not done and nothing was spent: "+rerr.Error())
		}
		if errors.Is(rerr, ErrRespecNeedsVerb) {
			r.noteStanding("free respec", "the plan asks for a refund of "+scope+" only, which needs the fork verb; not wired, nothing was reset")
		}
		return true, false
	}
	if !ok || (in.Kind != points.SpendGold && rb.Token != d2.TokenUsed) || (scope != leveler.RefundStats && !rb.SkillsZero) {
		r.respecFailed(in)
		return true, true
	}
	if _, err := d.Store.ResetDone(r.e.Clock.Now()); err != nil {
		return true, true
	}
	if d.Expected != nil {
		if es, et, ok := d.Expected(snap, scope); ok && (abs(es-rb.SkillPts) > respecBigMismatch || abs(et-rb.StatPts) > respecBigMismatch) {
			r.loop.respec.held = true
			r.e.Log.Warn("respec: readback off by more than 5 points, spending paused", "skillPts", rb.SkillPts, "wantSkill", es, "statPts", rb.StatPts, "wantStat", et)
			r.noteStanding("free respec", "the reset returned a different number of points than expected; spending paused")
			return true, false
		}
	}
	r.e.Log.Info("respec: reset done", "difficulty", in.Difficulty, "refund", scope, "skillPts", rb.SkillPts, "statPts", rb.StatPts, "skillsZero", rb.SkillsZero)
	in.Phase = points.PhaseSpend
	return r.respecSpend(ctx, c, in)
}

// respecPaidReset pays the stash once for the order and runs the reset that needs no free token (D7: the free token and
// word 41 stay as they are). Unwired, it fails typed before any gold moves.
func (r *Runner) respecPaidReset(ctx context.Context, in points.RespecIntent) (RespecReadback, error) {
	d := r.d.Respec
	if d.PayGold == nil || d.GoldReset == nil {
		return RespecReadback{}, ErrRespecGoldNotWired
	}
	if in.Phase == points.PhaseReset { // the payment is idempotent by order id, so a retry never charges twice
		if err := d.PayGold(ctx, in.Price, in.Order); err != nil {
			return RespecReadback{}, err
		}
	}
	return d.GoldReset(ctx, in.Order)
}

// respecFailed: backoff, and after the third backoff of a difficulty give the step up (MISSED, Needs-you row).
func (r *Runner) respecFailed(in points.RespecIntent) {
	d := r.d.Respec
	now := r.e.Clock.Now()
	if r.loop.respec.backoffs == nil {
		r.loop.respec.backoffs = map[string]int{}
	}
	r.loop.respec.backoffs[in.Difficulty]++
	r.loop.respec.skipUntil = now.Add(respecBackoff)
	r.e.Log.Warn("respec: attempt failed", "difficulty", in.Difficulty, "backoffs", r.loop.respec.backoffs[in.Difficulty])
	if r.loop.respec.backoffs[in.Difficulty] < respecMaxBackoffs {
		return
	}
	_, _ = d.Store.ClearRespecIntent(now)
	if in.Kind != "" { // the player's switch: the token stays open, the order is dropped, the player may order again
		r.respecAsk("Plan switch did not work", fmt.Sprintf("The respec failed %d times and the order is dropped; nothing was spent that the game did not confirm.", respecMaxBackoffs))
		return
	}
	_, _ = d.Store.MarkRespecMissed(in.Difficulty, now)
	r.respecAsk("Free respec did not work", fmt.Sprintf("Akara's free reset failed %d times in %s; the step is given up. Spend the points yourself.", respecMaxBackoffs, in.Difficulty))
}

// respecSpend runs the spend pass, hotkeys, the final read-back and the completion. An unfinished spend holds the
// hero in town (design 3.4).
func (r *Runner) respecSpend(ctx context.Context, c control, in points.RespecIntent) (bool, bool) {
	d := r.d.Respec
	var tbl *leveler.Build
	var err error
	if in.Kind != "" {
		// The player's switch: ResetDone moved the lock to the chosen plan, whose first table is the one to spend toward.
		tbl, err = d.Load(in.To)
	} else {
		src, serr := d.Source()
		if serr != nil || src == nil {
			return false, true
		}
		cls := ""
		if s := r.poll(); s != nil && s.Player != nil {
			cls = strings.ToLower(s.Player.Class.String())
		}
		tbl, err = leveler.ResolveActive(src, in.To, cls, d.Load)
	}
	if err != nil {
		r.e.Log.Warn("respec: target table not resolved", "to", in.To, "err", err)
		return false, true
	}
	ok := r.do(ctx, c, StateInTown, "Spending the respec points", sec(r.cfg.TownTimeoutSec), "respec spend", func(ctx context.Context) error {
		if err := d.Akara.Spend(ctx, tbl); err != nil {
			return err
		}
		return d.Akara.Rebind(ctx)
	})
	if s := r.poll(); !ok || s == nil || s.Player == nil || s.Player.StatPoints+s.Player.SkillPoints > 0 {
		r.noteStanding("free respec", "respec spend incomplete: points are waiting")
		return true, true
	}
	if err := d.Store.CompleteRespec(in.Difficulty, in.To, r.e.Clock.Now()); err != nil {
		return true, true
	}
	r.e.Log.Info("respec: done", "difficulty", in.Difficulty, "table", in.To)
	return true, false
}
