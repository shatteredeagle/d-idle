package main

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/resource"
)

// Merc decision functions (hero lane): when to revive, hire, wait and refill. The wiring (seams, adapters, state read)
// stays in mercwire.go.

// quoteFor is the real revive price to use for a merc of this level, 0 when none is known: the quote of this dead
// spell, else the last read one while the merc level is unchanged and it is younger than merc.quoteMaxAgeHours game
// hours. The formula is only the first-visit fallback (g2g M2). Caller holds mu.
func (w *mercWire) quoteFor(level int) int {
	if w.quote > 0 {
		return w.quote
	}
	l := w.last
	if l.price <= 0 || l.level != level {
		return 0
	}
	if h := w.e.Tune.Merc.QuoteMaxAgeHours; h > 0 && w.now().Sub(l.at) >= time.Duration(h)*time.Hour {
		return 0
	}
	return l.price
}

// noteQuickDeath records a death that came within merc.quickDeathSec of the last revive and logs when the cap starts the
// back-off. Caller holds mu.
func (w *mercWire) noteQuickDeath() {
	k := w.knobs
	if w.e != nil && w.e.Tune != nil {
		t := w.e.Tune.Merc
		k.QuickDeathSec, k.QuickDeathCap, k.BackoffMin = t.QuickDeathSec, t.QuickDeathCap, t.BackoffMin
	}
	now := w.now()
	if k.QuickDeathSec <= 0 || len(w.revives) == 0 || now.Sub(w.revives[len(w.revives)-1]) > time.Duration(k.QuickDeathSec)*time.Second {
		return
	}
	w.quick = append(within(w.quick, now), now)
	if len(w.quick) == k.QuickDeathCap {
		w.log.Warn(merc.LogBackoff(len(w.quick), k.QuickDeathSec, k.BackoffMin))
	}
}

// backoffLeft is the time an automatic revive still waits after too many quick deaths. Caller holds mu.
func (w *mercWire) backoffLeft(now time.Time, k merc.Knobs) time.Duration {
	w.quick = within(w.quick, now)
	if k.QuickDeathSec <= 0 || k.BackoffMin <= 0 || len(w.quick) < k.QuickDeathCap {
		return 0
	}
	return max(0, time.Duration(k.BackoffMin)*time.Minute-now.Sub(w.quick[len(w.quick)-1]))
}

func within(ts []time.Time, now time.Time) (kept []time.Time) {
	for _, t := range ts {
		if now.Sub(t) < time.Hour {
			kept = append(kept, t)
		}
	}
	return kept
}

// havePotions reports a healing or rejuvenation potion in belt or pack. Without a catalog it reports false (fail
// closed: the revive then waits for "kit").
func (w *mercWire) havePotions(s *d2.Snapshot) (potions bool) {
	if w.cat == nil || s == nil || s.Inventory == nil {
		return false
	}
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || (u.Item.Where != d2.ContBelt && u.Item.Where != d2.ContInventory) {
			continue
		}
		m, ok := w.cat.Item(u.Class)
		if !ok {
			continue
		}
		if m.Potion == bot.PotionHealing || m.Potion == bot.PotionRejuv {
			potions = true
		}
	}
	if !potions && !w.healingPlanned(s) {
		potions = true // a belt plan without a healing column asks for none (docs/belt-plan.md)
	}
	return potions
}

// healingPlanned reports whether the player's belt plan (resource.beltPlan and the column overrides) holds a healing
// or rejuvenation column. The default spec keeps today's answer (true). The build name is not known here, so a spec
// that only overrides single columns is laid over the class plan (U for the mana-heavy build table). A spec that does
// not resolve keeps the old behaviour; the town and kit gate log that error.
func (w *mercWire) healingPlanned(s *d2.Snapshot) bool {
	spec := resource.SpecOfEnv(w.e.Tune.Resource)
	if spec.IsDefault() || s == nil || s.Player == nil {
		return true
	}
	plan, err := spec.PlanFor(resource.Input{Class: s.Player.Class, Level: s.Player.Level, Diff: s.Player.Difficulty})
	return err != nil || plan.HasHealing()
}

// kitFull: a town portal and at least resource.kitMinHP healing (or rejuvenation) and kitMinMP mana potions are
// carried, so the kit was just filled and the next refill is not due.
func (w *mercWire) kitFull(s *d2.Snapshot) bool {
	if w.cat == nil || s == nil || s.Inventory == nil {
		return false
	}
	var tp bool
	var hp, mp int
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || (u.Item.Where != d2.ContBelt && u.Item.Where != d2.ContInventory) {
			continue
		}
		m, ok := w.cat.Item(u.Class)
		if !ok {
			continue
		}
		switch {
		case strings.Contains(m.Name, "Town Portal"):
			tp = true
		case m.Potion == bot.PotionHealing || m.Potion == bot.PotionRejuv:
			hp++
		case m.Potion == bot.PotionMana:
			mp++
		}
	}
	rt := w.e.Tune.Resource
	minHP := rt.KitMinHP
	if !w.healingPlanned(s) {
		minHP = 0
	}
	return tp && hp >= minHP && mp >= rt.KitMinMP
}

// auto says whether the bot may act for the mercenary by itself (merc.auto, read live: the earned automation lays it
// while the hero plays). False: only the player's orders claim, hire or revive.
func (w *mercWire) auto() bool { return w.e == nil || w.e.Tune == nil || w.e.Tune.Merc.Auto != 0 }

// autoHire says the bot may hire or rehire by itself (merc.autoHire, read live).
func (w *mercWire) autoHire() bool {
	return w.e == nil || w.e.Tune == nil || w.e.Tune.Merc.AutoHire != 0
}

func mercCtx(w *mercWire, s *d2.Snapshot) merc.Ctx {
	now := w.now()
	w.mu.Lock()
	w.deaths, w.revives = within(w.deaths, now), within(w.revives, now)
	c := merc.Ctx{RevivesLastHour: len(w.revives), DeathsLastHour: len(w.deaths), Knobs: w.knobs}
	w.mu.Unlock()
	if w.e != nil && w.e.Tune != nil {
		t := w.e.Tune.Merc
		c.Knobs.RevivePursePct = t.RevivePursePct
		c.Knobs.ReviveKitPct, c.Knobs.QuickDeathSec, c.Knobs.QuickDeathCap, c.Knobs.BackoffMin = t.ReviveKitPct, t.QuickDeathSec, t.QuickDeathCap, t.BackoffMin
	}
	w.mu.Lock()
	c.BackoffLeft = w.backoffLeft(now, c.Knobs)
	w.mu.Unlock()
	c.Gold, c.Difficulty = s.Player.Gold+s.Player.StashGold, merc.Difficulty(s.Player.Difficulty)
	c.Act = s.Player.Act + 1
	c.PlayerClass = s.Player.Class.String()
	c.EarlyRogue = merc.EarlyRogueFor(c.PlayerClass)
	c.HavePotions = w.havePotions(s)
	c.Kit = kitRefill(w.e)
	c.KitFull = w.kitFull(s)
	c.Level = s.Player.Level
	if f := spendCappedFn.Load(); f != nil {
		c.SpendCapped = (*f)()
	}
	if w.order.Load() {
		c.SpendCapped, c.Knobs.RevivePursePct, c.BackoffLeft = false, 0, 0 // the player's own order: the same rule as merc.PlayerRevive's button
	}
	return c
}

// kitRefill is the full kit refill in gold from the resource knobs (merc.KitRefill).
func kitRefill(e *env.Env) int {
	rt := e.Tune.Resource
	return merc.KitRefill(rt.KitTPGold, rt.KitPotionGold, rt.KitMinHP, rt.KitMinMP)
}

// GoldFarm is bot.MercGoldFarm: true while the merc is dead or missing, gold cannot pay the next merc action and the
// character is below merc.goldFarmMaxLevel. The price is the real quote once one was read (quoteFor), else the formula estimate, or the Normal hire quote.
// Logs `merc: gold farm on|off` once per change.
func (w *mercWire) GoldFarm(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || !w.auto() { // the bot must not change its route to earn gold the player has not asked for
		return false
	}
	st, err := w.State()
	if err != nil || !st.Known {
		return false
	}
	c := mercCtx(w, s)
	missing, price := !st.Owned, hireQuote(s.Player)
	need := 0
	if st.Owned && !st.Alive {
		missing, price = true, merc.ReviveCost(max(st.Level, 1))
		w.mu.Lock()
		if q := w.quoteFor(st.Level); q > 0 {
			price = q
		}
		w.mu.Unlock()
		need = merc.ReviveNeed(c, price)
	} else {
		need = merc.GoldNeed(c, price)
	}
	// The budget sees the merc and level part alone (GoldFarm with gold 0, need 1) so it can tell the early end at the bar.
	eligible := missing && merc.GoldFarm(true, 0, 1, s.Player.Level, w.knobs)
	w.mu.Lock()
	on, ended := w.budget.Step(w.now(), eligible, c.Gold, need, w.knobs)
	changed := on != w.farmOn
	w.farmOn = on
	w.mu.Unlock()
	if ended == merc.FarmEndBudget {
		w.log.Info(merc.LogFarmBudget(w.knobs, need, c.Gold))
	}
	if changed {
		reason := ""
		switch {
		case !missing:
			reason = "merc-back"
		case c.Gold >= need:
			reason = "gold-reached"
		default:
			reason = "other"
		}
		w.log.Info(merc.LogGoldFarmReason(on, need, c.Gold, s.Player.Level, reason))
	}
	return on
}

// Waiting for the merc after a portal or waypoint (merc.ShouldWaitForMerc).
const (
	mercWaitMax  = 6 * time.Second // the longest wait for her to catch up
	mercWaitStep = 500 * time.Millisecond
	mercNearDist = 12 // subtiles: nearer than this counts as arrived (U: judgment; the unit table lists her within the view)
)

// WaitForMerc is bot.MercWait: after a town portal (why "portal") or a waypoint, hold still until a living merc is near
// or mercWaitMax has passed, then go on. Bounded; nothing for a missing, dead or unknown merc. Writes
// `merc: waiting (<why>)` when it waits at all and `merc: wait over ...` when it ends.
func (w *mercWire) WaitForMerc(ctx context.Context, why string) {
	waited := 0
	maxMs := int(mercWaitMax / time.Millisecond)
	logged := false
	for {
		st, err := w.rd.State() // fresh: the cached State could be 5 s old
		if err != nil {
			return
		}
		s, serr := w.e.Snapshot()
		if serr != nil || s == nil || s.Player == nil || s.Player.InTown() {
			return
		}
		m := d2.FindMerc(s)
		near := m.Alive && max(abs(m.X-s.Player.X), abs(m.Y-s.Player.Y)) <= mercNearDist
		if !merc.ShouldWaitForMerc(st, near, waited, maxMs) {
			if logged {
				w.log.Info(merc.Prefix + "wait over waited_ms=" + strconv.Itoa(waited) + " near=" + strconv.FormatBool(near))
			}
			return
		}
		if !logged {
			logged = true
			w.log.Info(merc.Prefix + "waiting for the merc why=" + why)
		}
		w.e.Clock.Sleep(mercWaitStep)
		waited += int(mercWaitStep / time.Millisecond)
		if ctx.Err() != nil {
			return
		}
	}
}

// ReviveStep is the town-visit step: if the merc is known dead and the policy says so, revive. Returns what happened
// as one short string for the chore report ("" nothing to do). Revive is U on every game (docs/merc-wire.md): a
// failed attempt is logged and costs nothing but time; the revive cap counts attempts that paid.
func (w *mercWire) ReviveStep(ctx context.Context, s *d2.Snapshot) string {
	if !w.auto() {
		return ""
	}
	return w.reviveStep(ctx, s, false)
}

// ReviveFirst is the revive attempt BEFORE the chores shop (g2e F5): the step used to run after every purchase, so a
// funded hero had spent the gold on discretionary buys and the revive saw a poor purse (U: seed 17 never revived).
// Before the shop the kit is not bought yet, so the kit test is waived; the small revive reserve (merc.reviveReserve*)
// is all that stays back, and the stash covers a shortfall through fundRevive. A refusal here is
// silent: the normal step after the chores decides and logs.
func (w *mercWire) ReviveFirst(ctx context.Context, s *d2.Snapshot) string {
	if !w.auto() {
		return ""
	}
	return w.reviveStep(ctx, s, true)
}

func (w *mercWire) reviveStep(ctx context.Context, s *d2.Snapshot, first bool) string {
	if s == nil || s.Player == nil || !s.Player.InTown() {
		return ""
	}
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned || st.Alive {
		return ""
	}
	c := mercCtx(w, s)
	w.mu.Lock()
	backoff := !w.reviveFailAt.IsZero() && w.now().Sub(w.reviveFailAt) < mercSkipGap
	w.mu.Unlock()
	if backoff {
		return "merc revive skipped: backoff after a failed attempt"
	}
	if what, done := w.rehireStep(ctx, s, st); done {
		return what
	}
	if first {
		// Survival first: with no healing potion carried the shop runs before the revive (the revive then runs
		// after it with the optional buys held back, town.mercReserve); the game itself needs gold only.
		if !c.HavePotions {
			return ""
		}
		c.Gold = s.Player.Gold
		if w.bank != nil {
			c.Gold += s.Player.StashGold // fetched below before the payment
		}
	}
	w.mu.Lock()
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	dec, price := merc.ShouldRevive(st, c, quote)
	if !dec.Do && dec.Reason == merc.ReasonGold && quote == 0 {
		// The level estimate overshoots, so the real quote may be affordable (see QuoteProber).
		if q := w.probeQuote(ctx, c.Gold, st.Level); q > 0 {
			dec, price = merc.ShouldRevive(st, c, q)
			quote = q
		}
	}
	if first {
		w.mu.Lock()
		w.shortFirst = !dec.Do && dec.Reason == merc.ReasonGold
		w.mu.Unlock()
		if !dec.Do {
			return ""
		}
	}
	w.mu.Lock()
	w.lastDec = dec.Reason
	w.mu.Unlock()
	need := merc.ReviveNeed(c, price)
	if !dec.Do {
		w.logSkip(dec.Reason, price, c.Gold, need, merc.ReviveAttrs(st, c, quote))
		if dec.Reason == merc.ReasonGold || dec.Reason == merc.ReasonStopped {
			w.mu.Lock()
			first := w.waitNeed != need
			w.waitNeed = need
			w.mu.Unlock()
			if first {
				w.log.Info(merc.LogGoldWait(need, c.Gold))
			}
		}
		return "merc revive skipped: " + dec.Reason
	}
	w.mu.Lock()
	w.waitNeed = 0
	w.mu.Unlock()
	if w.rev == nil {
		w.logSkip("no reviver", price, c.Gold, need, merc.ReviveAttrs(st, c, quote))
		return "merc revive skipped: no reviver"
	}
	est := price
	w.fundRevive(ctx, s, price)
	paid, err := w.rev.Revive(ctx)
	if err != nil {
		w.mu.Lock()
		w.reviveFailAt = w.now()
		w.mu.Unlock()
		w.logSkip("failed: "+err.Error(), price, c.Gold, need, merc.ReviveAttrs(st, c, quote))
		return "merc revive failed"
	}
	w.mu.Lock()
	w.revives = append(w.revives, w.now())
	w.quote = 0
	w.curAt = time.Time{} // re-read: the merc should be alive now
	w.mu.Unlock()
	if q, ok := w.rev.(interface{ Quote() int }); ok && q.Quote() > 0 {
		est = q.Quote() // the exact quoted price replaces the level estimate in the log
	}
	w.log.Info(merc.LogRevived(paid, st.Level, est) + merc.ReviveAttrs(st, c, quote))
	return "merc revived"
}

// rehireStep buys a new merc instead of paying the revive when merc.ShouldHire says so (merc.rehireRatio > 0, the dead
// merc wears nothing, the revive quote is at least ratio x the hire price, DARK). done=false hands over to the revive
// path: the rule is off, no row qualifies, or the window could not be read (nothing was paid). done=true: the hire was
// tried; the next town visit decides again.
func (w *mercWire) rehireStep(ctx context.Context, s *d2.Snapshot, st merc.MercState) (string, bool) {
	if w.rehirer == nil || !w.autoHire() || w.knobs.RehireRatio <= 0 || !st.Known || !st.Owned || st.Alive || merc.GearBlocksReplace(st) {
		return "", false
	}
	w.mu.Lock()
	backoff := !w.rehireFailAt.IsZero() && w.now().Sub(w.rehireFailAt) < mercSkipGap
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	if backoff {
		return "", false
	}
	fail := func(why string) {
		w.mu.Lock()
		w.rehireFailAt = w.now()
		w.mu.Unlock()
		w.log.Warn(merc.Prefix + "rehire " + why)
	}
	offers, err := w.rehirer.Window(ctx)
	if err != nil {
		fail("window unreadable (" + err.Error() + ")")
		return "", false
	}
	defer w.rehirer.Close(ctx)
	c := mercCtx(w, s)
	c.ReviveQuote = quote
	best := -1
	for i, o := range offers {
		if d := merc.ShouldHire(o, st, c); d.Do && (best < 0 || o.Price < offers[best].Price) {
			best = i
		}
	}
	if best < 0 {
		return "", false
	}
	o := offers[best]
	w.fundRevive(ctx, s, o.Price)
	paid, err := w.rehirer.Hire(ctx, o.Row)
	if paid <= 0 {
		if err == nil {
			err = errors.New("nothing paid")
		}
		fail("failed (" + err.Error() + ")")
		return "merc rehire failed", true
	}
	if err != nil {
		w.log.Warn(merc.Prefix + "rehire paid but unconfirmed (" + err.Error() + ")")
	}
	w.mu.Lock()
	w.hiredClass, w.hiredAura = o.Class, o.Aura
	w.curAt, w.quote = time.Time{}, 0
	w.mu.Unlock()
	w.log.Info(merc.LogHired(o.Class, o.Aura, paid, c.Gold, c.Gold-paid))
	return "merc rehired", true
}

func (w *mercWire) takeShortFirst() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	v := w.shortFirst
	w.shortFirst = false
	return v
}

// probeQuote reads the real revive price once while the merc stays dead (the quote of a dead merc does not change) and
// keeps it for the policy and the gold farm. 0 when the purse is too small to matter, the reviver cannot probe or the
// read failed (logged once per visit with the refusal; the estimate then decides).
func (w *mercWire) probeQuote(ctx context.Context, gold, level int) int {
	p, ok := w.rev.(QuoteProber)
	if !ok || gold < probeMinGold {
		return 0
	}
	q, err := p.Probe(ctx)
	if err != nil {
		// Once per town visit; the next visit probes again, nothing is refused for good.
		now := w.now()
		w.mu.Lock()
		again := w.quoteLogAt.IsZero() || now.Sub(w.quoteLogAt) >= mercSkipGap
		w.quoteLogAt = now
		w.mu.Unlock()
		if again {
			w.log.Warn(merc.Prefix + "revive quote unreadable (" + err.Error() + "), retry on the next visit")
		}
		return 0
	}
	if q > 0 {
		w.mu.Lock()
		w.quote = q
		w.last = readQuote{price: q, level: level, at: w.now()}
		w.mu.Unlock()
		w.log.Info(merc.Prefix + "revive quote read price=" + strconv.Itoa(q) + " gold=" + strconv.Itoa(gold))
	}
	return q
}

// probeMinGold: below this a purse cannot pay any revive (the cheapest quote seen was 120), so the walk to the NPC is saved.
const probeMinGold = 100

// fundRevive moves the part of the price that the pack lacks out of the stash. price is the formula estimate from the
// player level, an upper bound (U: the merc is usually a few levels behind), so at worst a little too much is carried
// until the next bank round. A failure is logged and the revive is tried anyway (it refuses cheaply on a poor pack).
func (w *mercWire) fundRevive(ctx context.Context, s *d2.Snapshot, price int) {
	short := min(price-s.Player.Gold, s.Player.StashGold)
	if short <= 0 {
		return
	}
	if w.bank == nil {
		w.log.Warn(merc.Prefix + "revive pays from the pack, no stash access (short " + strconv.Itoa(short) + ")")
		return
	}
	if err := w.bank.WithdrawGold(ctx, short); err != nil {
		w.log.Warn(merc.Prefix + "stash withdrawal for the revive failed (" + err.Error() + ")")
		return
	}
	w.log.Info(merc.Prefix + "withdrew " + strconv.Itoa(short) + " gold for the revive")
}

// logSkip writes the revive refusal (reason, price, gold, need) at WARN so the journal and the soak extras log carry
// it, once per town visit: calls less than mercSkipGap apart are one visit (g2e F5: the INFO line was invisible and
// seed 17's missing revive could not be explained).
func (w *mercWire) logSkip(reason string, price, gold, need int, attrs string) {
	now := w.now()
	w.mu.Lock()
	again := w.skipLogAt.IsZero() || now.Sub(w.skipLogAt) >= mercSkipGap
	w.skipLogAt = now
	w.mu.Unlock()
	if again {
		w.log.Warn(merc.LogReviveSkipped(reason, price, gold, need) + attrs)
	}
}

// mercSkipGap separates town visits for logSkip.
const mercSkipGap = 2 * time.Minute

// reviveAfterKit is merc.reviveAfterKit, read live: the SoloLeveling order buys the kit before the merc is paid.
func (w *mercWire) reviveAfterKit() bool {
	return w.e != nil && w.e.Tune != nil && w.e.Tune.Merc.ReviveAfterKit != 0
}

// reviveTrip asks for a town visit while the merc is dead and the revive policy would pay now. The legacy merc chore
// (bot.mercWanted) cannot see through this wrapper, so before this a dead merc waited for the next trip of another
// reason (Doofer: 22 minutes dead with 98k in the stash). The step itself is reviveStep, so the bar, the hourly cap and
// the failure backoff are the policy's own; a failed attempt (reviveFailAt) holds the trip back for mercSkipGap.
func (w *mercWire) reviveTrip(s *d2.Snapshot) (bool, string) {
	if s == nil || s.Player == nil || w.rev == nil {
		return false, ""
	}
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned || st.Alive {
		return false, ""
	}
	c := mercCtx(w, s)
	w.mu.Lock()
	backoff := !w.reviveFailAt.IsZero() && w.now().Sub(w.reviveFailAt) < mercSkipGap
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	if backoff {
		return false, ""
	}
	if dec, price := merc.ShouldRevive(st, c, quote); dec.Do {
		return true, "merc dead, revive due (gold " + strconv.Itoa(c.Gold) + ", need " + strconv.Itoa(merc.ReviveNeed(c, price)) + ")"
	}
	return false, ""
}

// noMercEvery spaces the `merc: none` explanation.
const noMercEvery = 10 * time.Minute

// noteNoMerc says why a character with no merc has none, once per noMercEvery: the policy's own verdict on the Act 1
// Rogue (the paid hire waits for Blood Raven unless the class trait allows it early) and whether a hire window reader
// exists at all (production has none: nothing can hire, so a Paladin stayed unhired for hours, 2026-11-27).
func (w *mercWire) noteNoMerc(s *d2.Snapshot) {
	if s == nil || s.Player == nil {
		return
	}
	st, err := w.State()
	if err != nil || !st.Known || st.Owned {
		return
	}
	now := w.now()
	w.mu.Lock()
	due := w.noMercAt.IsZero() || now.Sub(w.noMercAt) >= noMercEvery
	if due {
		w.noMercAt = now
	}
	w.mu.Unlock()
	if !due {
		return
	}
	line := noMercWhy(mercCtx(w, s), st)
	w.mu.Lock()
	w.lastDec = line
	w.mu.Unlock()
	w.log.Info(merc.Prefix + line)
}

// noMercWhy is the text of noteNoMerc: the verdict ShouldHire gives a one-gold Act 1 Rogue offer, plus the missing hire window reader.
func noMercWhy(c merc.Ctx, st merc.MercState) string {
	arrow, _ := d2.DefaultMercAura("rogue") // text only; the row is validated at load
	probe := merc.HireOffer{Class: merc.ClassRogue, Aura: arrow, Price: 1}
	line := "none at clvl " + strconv.Itoa(c.Level) + " (" + c.PlayerClass + "): act 1 rogue hire " + merc.ShouldHire(probe, st, c).Reason
	return line + "; no hire window reader wired, so no paid hire can happen"
}
