package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/cheat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

// The live Akara adapter of the d2d backend (docs/respec-driver.md, card respecdriver). Product default: the REAL Akara dialog,
// walk to her, pick "Reset Stat/Skill Points", Yes in the confirm menu, exactly the clicks a player makes. The fork verb
// `debug respec` is the lab and test path, the only way to a refund other than both (NOT game behaviour), and the typed
// fallback when the dialog fails while the token is still open. Ships DARK behind the knob respec.driver (default 0).
//
// V live (lab d2d, hidden slot, 2026-12-04): see docs/probes/respec-verb-2026-12-04.md for what ran; the lines marked there U did not.

const (
	respecLineText = "reset" // "Reset Stat/Skill Points", Akara's fourth line while the token is open
	// The confirm menu (V live, probe doc): header "Reset Stat/Skill Points" (string 0x2ba0), the confirm line "ok" (0xd49) and
	// "cancel" (0xd48). The English text is "ok", not "Yes"; "yes" is kept for a localized build. Exact match, never contains.
	respecMenuWait   = 4 * time.Second
	respecSpendCap   = 400 // design 3.2 step 5: about 400 actions or 8 minutes, whichever comes first
	respecSpendLimit = 8 * time.Minute
)

// akaraD2D implements bot.Respecer and bot.VerbRespecer over the d2d control client.
type akaraD2D struct {
	C        *d2dctl.Client
	Snap     func() (*d2.Snapshot, error)
	Progress func(ctx context.Context) (*d2.PlayerProgress, error)
	Verb     d2dctl.Respecer // nil: no verb
	// Payer and GoldVerb are the paid respec (both nil unless the fork lists vault.paygold and hero.respecgold).
	Payer    d2dctl.GoldPayer
	GoldVerb d2dctl.GoldRespecer
	Desk     *points.Desk // Spend runs its allocator; nil: nothing to spend with
	RebindFn func(ctx context.Context) error
	Now      func() time.Time
	Sleep    func(time.Duration)
	Classes  []*data.CharClass // the class start attributes (the model of the read-back)

	pre *[4]int // base attributes (str, dex, vit, ene) read just before the reset
}

// notePre reads the base attributes before the reset so the read-back has its model; a failed read leaves the model off.
func (a *akaraD2D) notePre(ctx context.Context) {
	a.pre = nil
	if a.C == nil {
		return
	}
	if b, ok, err := a.C.BaseAttrs(ctx); err == nil && ok {
		a.pre = &b
	}
}

// expected is the design's model (section 1): unspent skill points = before + every base skill level, unspent stat points =
// before + (base attribute - class start) summed; a scope refunds only its half. ok is false without the class table or the
// base attributes read before the reset.
func (a *akaraD2D) expected(s *d2.Snapshot, scope string) (skill, stat int, ok bool) {
	if s == nil || s.Player == nil || a.pre == nil {
		return 0, 0, false
	}
	cls := int(s.Player.Class)
	if cls < 0 || cls >= len(a.Classes) || a.Classes[cls] == nil {
		return 0, 0, false
	}
	c := a.Classes[cls]
	skill, stat = s.Player.SkillPoints, s.Player.StatPoints
	if scope != leveler.RefundStats {
		for _, sk := range s.Player.Skills {
			skill += sk.Level
		}
	}
	if scope != leveler.RefundSkills {
		stat += (a.pre[0] - c.Str) + (a.pre[1] - c.Dex) + (a.pre[2] - c.Vit) + (a.pre[3] - c.Int)
	}
	return skill, stat, true
}

func (a *akaraD2D) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *akaraD2D) sleep(d time.Duration) {
	if a.Sleep != nil {
		a.Sleep(d)
		return
	}
	time.Sleep(d)
}

// GoToAkara walks to Akara and opens her dialog. Without Akara in the town's npcs the hero is not in the Act 1 town.
func (a *akaraD2D) GoToAkara(ctx context.Context) error {
	a.notePre(ctx)
	npcs, err := a.C.NPCs(ctx)
	if err != nil {
		return err
	}
	for _, n := range npcs.Items {
		if strings.EqualFold(n.Name, "Akara") {
			_, err := a.C.OpenNPCMenu(ctx, n.Index, 30*time.Second)
			return err
		}
	}
	return fmt.Errorf("%w: Akara is not among the npcs", bot.ErrRespecNotInTown)
}

// PickRespecLine clicks the fourth line. Absent line: ErrNoRespecLine (the token is closed or the menu is not Akara's).
func (a *akaraD2D) PickRespecLine(ctx context.Context) error {
	m, err := a.C.Menu(ctx)
	if err != nil {
		return err
	}
	l, ok := d2dctl.FindLine(m.Items, respecLineText)
	if !ok {
		return bot.ErrNoRespecLine
	}
	return a.choose(ctx, l)
}

// choose presses a dialog line the way the game does for a click on it. `menu choose` is the d2d verb for that (the same branch
// the click takes, no pointer, V live: a hover click at the Akara lines did not take on the lab build, see the probe doc); the
// pointer click is the fallback when the verb is missing.
func (a *akaraD2D) choose(ctx context.Context, l d2dctl.MenuLine) error {
	err := a.C.MenuChoose(ctx, l.Text)
	if err == nil {
		return nil
	}
	return a.C.HoverClick(ctx, l.X, l.Y, false)
}

// Confirm picks the confirm line ("ok", string 0xd49) of the confirm menu (title 0x2ba0, cancel 0xd48). It never presses anything but a
// line that reads exactly ok or yes; a menu that does not show one within the wait is an error and nothing is clicked.
func (a *akaraD2D) Confirm(ctx context.Context) error {
	deadline := a.now().Add(respecMenuWait)
	var seen []string
	for {
		m, err := a.C.Menu(ctx)
		if err == nil {
			if l, ok := confirmLine(m.Items); ok {
				return a.choose(ctx, l)
			}
			seen = menuTexts(m.Items)
		}
		if !a.now().Before(deadline) {
			if err == nil {
				err = fmt.Errorf("respec: the confirm menu shows no ok line (lines: %q)", seen)
			}
			return err
		}
		a.sleep(300 * time.Millisecond)
	}
}

// confirmLine finds the confirm line of the respec menu: a non-header line that reads exactly "ok" or "yes". Never "cancel".
func confirmLine(lines []d2dctl.MenuLine) (d2dctl.MenuLine, bool) {
	for i, l := range lines {
		if i == 0 {
			continue
		}
		if t := strings.ToLower(strings.TrimSpace(l.Text)); t == "ok" || t == "yes" {
			return l, true
		}
	}
	return d2dctl.MenuLine{}, false
}

func menuTexts(lines []d2dctl.MenuLine) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.Text
	}
	return out
}

// ReadBack reads the game: unspent points, base skill levels and quest word 41.
func (a *akaraD2D) ReadBack(ctx context.Context) (bot.RespecReadback, error) {
	s, err := a.Snap()
	if err != nil || s == nil || s.Player == nil {
		if err == nil {
			err = errors.New("respec: no player in the snapshot")
		}
		return bot.RespecReadback{}, err
	}
	rb := bot.RespecReadback{SkillsZero: true, SkillPts: s.Player.SkillPoints, StatPts: s.Player.StatPoints, Token: d2.TokenUnknown}
	for _, sk := range s.Player.Skills {
		if sk.Level != 0 {
			rb.SkillsZero = false
		}
	}
	if a.Progress != nil {
		if p, err := a.Progress(ctx); err == nil {
			rb.Token = p.RespecToken(min(max(int(s.Player.Difficulty), 0), 2))
		}
	}
	return rb, nil
}

// PayGold takes the price of a paid respec out of the stash, once per order id (idempotent in the fork).
func (a *akaraD2D) PayGold(ctx context.Context, amount int, order string) error {
	if a.Payer == nil {
		return bot.ErrRespecGoldNotWired
	}
	_, err := a.Payer.PayGold(ctx, amount, order)
	return err
}

// GoldReset runs `debug respecgold <order>` (no free token) and reads back from its reply. Token is unknown: the free token is
// not part of a paid respec.
func (a *akaraD2D) GoldReset(ctx context.Context, order string) (bot.RespecReadback, error) {
	if a.GoldVerb == nil {
		return bot.RespecReadback{}, bot.ErrRespecGoldNotWired
	}
	a.notePre(ctx)
	res, err := a.GoldVerb.RespecGold(ctx, order)
	if err != nil {
		return bot.RespecReadback{}, err
	}
	return bot.RespecReadback{SkillsZero: res.After.SkillLevels == 0, SkillPts: res.After.SkillPts, StatPts: res.After.StatPts, Token: d2.TokenUnknown}, nil
}

// ResetByVerb runs `debug respec <scope>` and reads back from the reply (before and after of the fork, not a second probe).
func (a *akaraD2D) ResetByVerb(ctx context.Context, scope string) (bot.RespecReadback, error) {
	if a.Verb == nil {
		return bot.RespecReadback{}, bot.ErrRespecNeedsVerb
	}
	a.notePre(ctx)
	res, err := a.Verb.Respec(ctx, scope)
	switch {
	case errors.Is(err, d2dctl.ErrRespecNoToken):
		return bot.RespecReadback{}, fmt.Errorf("%w: %w", bot.ErrRespecNoToken, err)
	case errors.Is(err, d2dctl.ErrRespecOff):
		return bot.RespecReadback{}, fmt.Errorf("%w: %w", bot.ErrRespecNeedsVerb, err)
	case err != nil:
		return bot.RespecReadback{}, err
	}
	tok := d2.TokenUnknown
	switch res.TokenAfter {
	case "used":
		tok = d2.TokenUsed
	case "open":
		tok = d2.TokenOpen
	case "none":
		tok = d2.TokenClosed
	}
	return bot.RespecReadback{SkillsZero: res.After.SkillLevels == 0, SkillPts: res.After.SkillPts, StatPts: res.After.StatPts, Token: tok}, nil
}

// Spend runs the points desk's allocator (the locked build, now following the target table) until nothing more is planned, at
// most respecSpendCap actions or respecSpendLimit. The leveler's own spending stays closed behind the desk (wirePoints).
func (a *akaraD2D) Spend(ctx context.Context, _ *leveler.Build) error {
	if a.Desk == nil {
		return errors.New("respec: no points desk to spend with")
	}
	start := a.now()
	for i := 0; i < respecSpendCap && a.now().Sub(start) < respecSpendLimit; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if a.Desk.AutoAllocOnce(ctx) == "" {
			return nil
		}
	}
	return nil // the chore reads the points back and holds the hero in town when some are left
}

// Rebind re-binds the hotkeys after the re-spend (the leveler's Rebind of the d2d wiring).
func (a *akaraD2D) Rebind(ctx context.Context) error {
	if a.RebindFn == nil {
		return nil
	}
	return a.RebindFn(ctx)
}

var (
	_ bot.Respecer     = (*akaraD2D)(nil)
	_ bot.VerbRespecer = (*akaraD2D)(nil)
)

// respecDriverOn reads the dark knob respec.driver (default 0).
func respecDriverOn(e *env.Env) bool { return e != nil && e.Tune != nil && e.Tune.Respec.Driver == 1 }

// wireRespecD2D installs the chore for the d2d backend. Inert unless the knob respec.planSwitch is 1 (the player's switch only) or respec.driver is 1 and the hero has a locked build
// with an enabled respec row (buildRespecDeps). The verb is built only when the fork answers `caps` with hero.respec; the dialog
// path needs nothing from the flags. PreferVerb comes from D2BOT_RESPEC_VERB=1 (lab and tests).
func wireRespecD2D(r *bot.Runner, d *points.Desk, e *env.Env, c *d2dctl.Client, db *data.DB, rebind func(context.Context) error, hero func() string) {
	if r == nil || d == nil || e == nil || c == nil || db == nil || !(respecDriverOn(e) || planSwitchOn(e)) {
		return
	}
	rd, ok := e.Read.(*d2denv.Reader)
	if !ok || rd == nil || rd.Source == nil {
		return
	}
	prog := rd.Source.Progress
	ak := &akaraD2D{C: c, Snap: e.Snapshot, Progress: prog, Desk: d, RebindFn: rebind, Now: e.Clock.Now, Sleep: e.Clock.Sleep, Classes: db.Classes}
	if caps, err := c.Caps(context.Background()); err == nil && d2dctl.HasCap(caps, d2dctl.CapRespec) {
		ak.Verb = &d2dctl.RespecVerb{C: c, Ledger: cheat.NewLedger(cheat.DefaultLedgerPath()), Actor: "bot:respec", Instance: os.Getenv("D2BOT_INSTANCE"),
			Character: hero(), Reason: "free Akara respec through the fork verb (card respecdriver)", Measured: measuredRun}
	}
	goldReady := false
	if caps, err := c.Caps(context.Background()); err == nil && goldRespecReady(caps) {
		goldReady = true
		inst, who := os.Getenv("D2BOT_INSTANCE"), hero()
		ak.Payer = &d2dctl.Pay{C: c, Ledger: cheat.NewLedger(cheat.DefaultLedgerPath()), Actor: "bot:respec", Instance: inst, Character: who,
			Measured: measuredRun, ReasonPrefix: d2dctl.ReasonRespecGold}
		ak.GoldVerb = &d2dctl.RespecGoldVerb{C: c, Ledger: cheat.NewLedger(cheat.DefaultLedgerPath()), Actor: "bot:respec", Instance: inst, Character: who, Measured: measuredRun}
	}
	token := respecTokenFunc(func() (*d2.PlayerProgress, error) { return prog(context.Background()) }, nil)
	load := func(n string) (*leveler.Build, error) { return leveler.LoadBuild(n, "") }
	deps := buildRespecDepsFor(d.Store(), load, token, ak, planSwitchOn(e), respecDriverOn(e))
	if deps == nil {
		return
	}
	if planSwitchOn(e) { // the page's plan switch: the desk decides, this chore runs the order
		d.SetSwitch(planSwitchHooks(token, measuredRun, goldReady))
	}
	deps.Verb = ak
	if goldReady {
		deps.PayGold, deps.GoldReset = ak.PayGold, ak.GoldReset
	}
	deps.PreferVerb = os.Getenv("D2BOT_RESPEC_VERB") == "1" && ak.Verb != nil
	deps.Expected = func(s *d2.Snapshot, scope string) (int, int, bool) { return ak.expected(s, scope) }
	r.SetRespec(deps)
}
