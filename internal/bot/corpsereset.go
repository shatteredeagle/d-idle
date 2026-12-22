package bot

import (
	"context"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// The corpse in town (user request 2026-11-25): a corpse that could not be fetched in the field is not given up. The game
// moves a corpse left behind to the town of the next game (V d2d: docs/d2d-spike.md, "Save and reload with a corpse": the
// corpse stands in town one cell from the arrival spot, also when it was made in the field), so after the last failed try the
// bot starts a fresh game and takes the corpse in town first thing. A corpse with nothing on it is not restored (V d2d), so
// a corpse worth nothing is not chased.

// corpseTownMaxAge: a pending corpse pickup older than this is dropped (the game was lost, the hero was moved on).
const corpseTownMaxAge = 15 * time.Minute

// corpseFreshRetries: how often a refused fresh game is retried before the pickup is given up.
const corpseFreshRetries = 3

// corpseLoadGrace: a corpse click that finds nothing in the first seconds of the new game is not a try: the corpse unit may not
// have loaded yet (idea 1 of docs/research/priorart/corpse-retrieval-prior-art-2026-12-07.md; Kolbot polls 2.5 s, UNVERIFIED for
// d2d). Game seconds on the bot clock, like every decision cadence (gclock). corpseLoadPoll is the wait between two looks.
const (
	corpseLoadGrace = 3 * time.Second
	corpseLoadPoll  = 500 * time.Millisecond
)

// corpseNudgeRing: subtile offsets tried, in order, when a click did not take the corpse (idea 2): stepping a few cells away and
// clicking again clears a click that landed on a blocked or overlapped spot. A free cell is one the mover can path to.
var corpseNudgeRing = []input.Point{{X: 3, Y: 0}, {X: -3, Y: 0}, {X: 0, Y: 3}, {X: 0, Y: -3}, {X: 3, Y: 3}, {X: -3, Y: -3}, {X: 3, Y: -3}, {X: -3, Y: 3}}

type corpseTownState struct {
	mu          sync.Mutex
	pending     bool
	since       time.Time
	equipBefore int
	tries       int
	arrived     time.Time // the first step in town of the new game (zero until then): the start of the load grace
	sweepNext   time.Time // the next standing sweep (corpseSweep)
	sweepFails  int
	claimed     bool      // a click took the body (found) but the gear was not on the hero yet: the next step books by the worn count
	first       bool      // reset-first order (bot.corpseResetFirst): no chore ran before the reset, so the pickup is followed by one chore round and a miss by one poverty rebuild
	lostFrom    int       // the worn count before the death (the rebuild is due while the hero wears less)
	deathAt     time.Time // the Time of the death record whose corpse this pickup is for (zero: none known)
}

func (c *corpseTownState) set(now time.Time, equip int) {
	c.mu.Lock()
	c.pending, c.since, c.equipBefore, c.tries, c.arrived, c.claimed, c.first = true, now, equip, 0, time.Time{}, false, false
	c.mu.Unlock()
}

func (c *corpseTownState) get() (pending bool, since time.Time, equip, tries int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pending, c.since, c.equipBefore, c.tries
}

func (c *corpseTownState) clear() {
	c.mu.Lock()
	c.pending = false
	c.mu.Unlock()
}

// takeClaim reports and clears the claim of a click that took the body.
func (c *corpseTownState) takeClaim() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	was := c.claimed
	c.claimed = false
	return was
}

func (c *corpseTownState) tried() {
	c.mu.Lock()
	c.tries++
	c.mu.Unlock()
}

// arrive stamps the first step in town and reports how long the hero has been there.
func (c *corpseTownState) arrive(now time.Time) time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.arrived.IsZero() {
		c.arrived = now
	}
	return now.Sub(c.arrived)
}

// resetForCorpse abandons the corpse of the field and starts a fresh game, so the game moves it to town. It goes home first
// when the hero stands in the field (the fresh game saves and leaves from anywhere, the walk home only keeps the hero safe).
func (r *Runner) resetForCorpse(ctx context.Context, snap *d2.Snapshot, why string, first bool, wornBefore int) {
	if r.d.Cycler == nil || r.d.CorpseTake == nil || snap == nil || snap.Player == nil {
		return
	}
	r.e.Log.Info("corpse: abandoned, resetting", "why", why)
	if !snap.Player.InTown() {
		if err := r.d.Town.ToTown(ctx); err != nil {
			r.e.Log.Warn("corpse: the way home failed, resetting from the field", "err", err)
		}
	}
	s := r.latest()
	if s == nil || s.Player == nil || isDead(s.Player) || ctx.Err() != nil {
		return
	}
	r.corpseTown.set(r.e.Clock.Now(), equipCount(s))
	r.corpseTown.mu.Lock()
	r.corpseTown.first, r.corpseTown.lostFrom = first, wornBefore
	r.corpseTown.mu.Unlock()
	r.obMu.Lock()
	if lr := r.dlog.last(); lr != nil {
		r.corpseTown.deathAt = lr.Time
	}
	r.obMu.Unlock()
	started, err := r.corpseFreshGame(ctx, s)
	if err != nil || !started {
		r.e.Log.Warn("corpse: the fresh game failed", "err", err, "refused", !started)
		r.corpseTown.clear()
		if first {
			r.resetFirstFallback("fresh game failed")
		}
	}
}

// corpseFreshGame starts the fresh game of the pickup. A refusal by the guard (one in flight, or the last ended under
// freshDebounce ago) is not a start: the pickup stays pending, no try is spent (tries only move in corpseTownStep, which
// does not run meanwhile), and the start is retried after the wait, a few times at most.
func (r *Runner) corpseFreshGame(ctx context.Context, s *d2.Snapshot) (bool, error) {
	for i := 0; ; i++ {
		started, err := r.tryFreshGameDiff(ctx, difficultyName(s.Player.Difficulty))
		if started || err != nil || i >= corpseFreshRetries || ctx.Err() != nil {
			return started, err
		}
		r.e.Log.Info("corpse: the fresh game was refused, waiting to retry", "wait", freshDebounce)
		r.pause(ctx, freshDebounce)
	}
}

// corpseTownStep takes the corpse in town in the new game, before anything else. It reports whether it acted.
func (r *Runner) corpseTownStep(ctx context.Context, snap *d2.Snapshot) bool {
	pending, since, before, tries := r.corpseTown.get()
	if !pending {
		return r.corpseSweep(ctx, snap)
	}
	if snap == nil || snap.Player == nil || isDead(snap.Player) {
		return false
	}
	if r.e.Clock.Now().Sub(since) > corpseTownMaxAge || tries >= 3 {
		r.e.Log.Info("corpse: not found in town, giving up", "tries", tries)
		r.corpseTown.clear()
		r.resetFirstFallback("corpse not found in town")
		return false
	}
	if !snap.Player.InTown() || snap.UI.BlockingPanelOpen() || r.hostileNear(snap, r.e.Tune.Bot.ClearRadius) > 0 {
		return false
	}
	if r.d.CorpseTake == nil {
		r.corpseTown.clear()
		return false
	}
	inTown := r.corpseTown.arrive(r.e.Clock.Now())
	if r.corpseTown.takeClaim() {
		if equipCount(snap) > before {
			r.e.Log.Info("corpse: recovered in town", "worn", equipCount(snap), "before", before)
			r.corpseTown.clear()
			r.corpseRetrieved()
			r.afterTownPickup(ctx)
			r.resetFirstChores()
			return true
		}
		if inTown >= corpseLoadGrace { // the click took nothing: a try, as a miss would be, after the grace
			r.corpseTown.tried()
		}
	}
	found, err := r.d.CorpseTake.TakeCorpse(ctx, snap.Player.Area)
	if err != nil {
		r.e.Log.Warn("corpse: the click failed", "err", err)
	}
	after := before
	if s := r.poll(); s != nil && s.Player != nil {
		after = equipCount(s)
	}
	if found && after > before {
		r.e.Log.Info("corpse: recovered in town", "worn", after, "before", before)
		r.corpseTown.clear()
		r.corpseRetrieved()
		r.afterTownPickup(ctx)
		r.resetFirstChores()
		return true
	}
	// The click took the body and the gear is not on yet: it arrives a step later (fable review D: 192 of 192 pickups returned the
	// worn set and all were booked as misses). Not a miss and not a try; the next step books it by the worn count.
	if found {
		r.corpseTown.mu.Lock()
		r.corpseTown.claimed = true
		r.corpseTown.mu.Unlock()
		r.pause(ctx, corpseLoadPoll)
		return true
	}
	// Inside the load grace nothing counts: the corpse unit may not be there yet or the click may not have landed (gearB
	// 2026-12-17: the three tries were gone within 2 s of the new game, 1 of 42 pickups worked). A try counts only after the
	// grace and after a click, which walks to the body, did not take it.
	if inTown < corpseLoadGrace {
		r.pause(ctx, corpseLoadPoll)
		return true
	}
	r.corpseTown.tried()
	r.nudgeForCorpse(ctx, snap, tries)
	return true
}

// takeFirst reports and clears the reset-first mark of the pending pickup (the fallback and the chore round run once).
func (c *corpseTownState) takeFirst() (first bool, lostFrom int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	first, lostFrom = c.first, c.lostFrom
	c.first = false
	return
}

// resetFirstChores is the one chore round after a reset-first pickup: the death-time chores were skipped, so the kit is
// restocked now that the gear is back on the hero. Nothing runs when the order was not reset-first.
func (r *Runner) resetFirstChores() {
	if first, _ := r.corpseTown.takeFirst(); !first {
		return
	}
	s := r.latest()
	if s == nil || s.Player == nil || isDead(s.Player) || r.loop.trip != nil {
		return
	}
	r.loop.trip = &trip{plan: r.fullChores("after death, corpse back"), returnTo: fieldArea(s.Player), emergency: true}
	r.setLastTrip(r.e.Clock.Now())
}

// resetFirstFallback: the town pickup found nothing (or never started). The poverty rebuild the original order runs after a
// failed retrieval runs now, once, when the hero is still short of gear.
func (r *Runner) resetFirstFallback(why string) {
	first, lostFrom := r.corpseTown.takeFirst()
	s := r.latest()
	if !first || s == nil || s.Player == nil || isDead(s.Player) || r.loop.trip != nil {
		return
	}
	plan := r.fullChores("poverty rebuild after " + why)
	if equipCount(s) < lostFrom {
		plan.Poverty, plan.GearTier = true, r.e.Tune.Bot.PovertyTier
	}
	r.e.Log.Info("corpse: reset-first fallback", "why", why, "worn", equipCount(s), "poverty", plan.Poverty)
	r.loop.trip = &trip{plan: plan, returnTo: fieldArea(s.Player), emergency: true}
	r.setLastTrip(r.e.Clock.Now())
}

// corpseRetrieved settles what the failed field retrieval left behind once the town pickup worked: the death record reads
// retrieved, and the poverty trip queued for the failed retrieval is dropped (the kit is back on the hero).
func (r *Runner) corpseRetrieved() {
	r.corpseTown.mu.Lock()
	at := r.corpseTown.deathAt
	r.corpseTown.deathAt = time.Time{}
	r.corpseTown.mu.Unlock()
	if !at.IsZero() {
		r.obMu.Lock()
		r.markCorpse(at, true, "retrieved in town")
		if err := r.dlog.save(r.cfg.DeathLogPath); err != nil {
			r.e.Log.Warn("death log not saved", "err", err)
		}
		r.obMu.Unlock()
	}
	if t := r.loop.trip; t != nil && t.emergency && t.plan.Poverty && t.stage == 0 {
		r.e.Log.Info("corpse: poverty trip dropped, the kit is back")
		r.loop.trip = nil
	}
}

// nudgeForCorpse steps to a free cell near the hero before the next click (idea 2). The cell varies with the try number so two
// failures do not retry the same spot. No path to any cell of the ring: no step, the next click is the same as before.
func (r *Runner) nudgeForCorpse(ctx context.Context, snap *d2.Snapshot, try int) {
	if r.d.Mover == nil || snap == nil || snap.Player == nil || ctx.Err() != nil {
		return
	}
	p := snap.Player
	for i := range corpseNudgeRing {
		o := corpseNudgeRing[(try+i)%len(corpseNudgeRing)]
		to := input.Point{X: p.X + o.X, Y: p.Y + o.Y}
		if _, err := r.d.Mover.PathTo(to); err != nil {
			continue
		}
		if err := r.d.Mover.GoTo(ctx, to); err != nil {
			r.e.Log.Warn("corpse: the nudge failed", "err", err)
		}
		return
	}
}

// afterTownPickup: the hero stands in town in its recovered kit. The returned gear is not a drop (baseline); the buffs are
// re-read (idea 3: the town path only baselined items while the field path asked for a buff) and the loop's need-buff edge is
// set; the fighter reads the worn weapon set again itself and casts only what its expiry state or recast timers say is due,
// so a kit recovered after a long reset leaves town with live buffs (idea 5). A failed buff is a warning, never a stop.
func (r *Runner) afterTownPickup(ctx context.Context) {
	r.baselineAfterCorpse()
	r.loop.needBuff = true
	if r.d.Fighter == nil || ctx.Err() != nil {
		return
	}
	if err := r.d.Fighter.Buff(ctx); err != nil {
		r.e.Log.Warn("corpse: buff after the pickup failed", "err", err)
		return
	}
}

// baselineAfterCorpse: the returned gear is not a drop.
func (r *Runner) baselineAfterCorpse() {
	if s := r.latest(); s != nil && s.Player != nil {
		r.obMu.Lock()
		r.baselineItems(s)
		r.obMu.Unlock()
	}
}

// corpseSweepEvery: how often a hero standing in town asks the game whether a corpse of its own lies there; corpseSweepBackoff
// after corpseSweepTries clicks that returned no gear.
const (
	corpseSweepEvery   = time.Minute
	corpseSweepBackoff = 15 * time.Minute
	corpseSweepTries   = 3
)

// corpseSweep takes a corpse the bot never tracked: the game moves a corpse left in the field to the town of the next game (V
// d2d), and the death before the corpse policy existed (user's gear, 11-24 20:52 EST, five pieces) lay in the Rogue Encampment for
// hours. Whenever the hero stands in town with nothing hostile near, a corpse that carries items is clicked, whether or not the
// bot ever marked it. Throttled: one read verb a minute.
func (r *Runner) corpseSweep(ctx context.Context, snap *d2.Snapshot) bool {
	if r.d.CorpseTake == nil || snap == nil || snap.Player == nil || isDead(snap.Player) || !snap.Player.InTown() ||
		snap.UI.BlockingPanelOpen() || r.hostileNear(snap, r.e.Tune.Bot.ClearRadius) > 0 {
		return false
	}
	now := r.e.Clock.Now()
	r.corpseTown.mu.Lock()
	if now.Before(r.corpseTown.sweepNext) {
		r.corpseTown.mu.Unlock()
		return false
	}
	r.corpseTown.sweepNext = now.Add(corpseSweepEvery)
	r.corpseTown.mu.Unlock()
	before := equipCount(snap)
	found, err := r.d.CorpseTake.TakeCorpse(ctx, snap.Player.Area)
	if err != nil {
		r.e.Log.Warn("corpse: the click failed", "err", err)
	}
	if !found {
		r.corpseTown.mu.Lock()
		r.corpseTown.sweepFails = 0
		r.corpseTown.mu.Unlock()
		return false
	}
	r.e.Log.Info("corpse: found in town at start", "area", snap.Player.Area, "worn", before)
	after := before
	if s := r.poll(); s != nil && s.Player != nil {
		after = equipCount(s)
	}
	if after > before {
		r.e.Log.Info("corpse: recovered in town", "worn", after, "before", before)
		r.corpseTown.mu.Lock()
		r.corpseTown.sweepFails = 0
		r.corpseTown.mu.Unlock()
		r.afterTownPickup(ctx)
		return true
	}
	r.nudgeForCorpse(ctx, snap, r.corpseTown.sweepFails)
	r.corpseTown.mu.Lock()
	defer r.corpseTown.mu.Unlock()
	if r.corpseTown.sweepFails++; r.corpseTown.sweepFails >= corpseSweepTries {
		r.corpseTown.sweepFails = 0
		r.corpseTown.sweepNext = now.Add(corpseSweepBackoff)
	}
	return true
}
