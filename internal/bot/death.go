package bot

import (
	"context"
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/task"
)

// Death handling (PLAN.md "Death is normal"). Death is a first-class state: the observer detects the transition
// (player dead mode or life 0) and records a DeathRecord; the loop then runs Recovering: wait for the respawn, apply
// the death policy (spiral breaker, pause rule), decide on the corpse, rebuild.
//
// diedTransition is the pure Died(prev, cur) rule. COMBAT is to expose its own; when it does, call that here instead.
func diedTransition(prev, cur *d2.Snapshot) bool {
	if cur == nil || cur.Player == nil || !isDead(cur.Player) {
		return false
	}
	return prev == nil || prev.Player == nil || !isDead(prev.Player)
}

const (
	whyRetrievalFailed = "retrieval failed, abandoned"
	whySecondDeath     = "second death during retrieval"
	// gearCorpseAge is how far back an older corpse is still believed to hold the gear (U).
	gearCorpseAge = 2 * time.Hour
)

type recovery struct {
	rec         DeathRecord
	target      time.Time // Time of the record whose corpse is retrieved when it is not rec (the older gear corpse)
	area        int
	pos         input.Point
	at          time.Time
	tries       int
	attempting  bool
	respawned   bool
	policyDone  bool
	decided     bool
	retrieve    bool
	why         string
	goldBefore  int
	equipBefore int
	warned      bool
	escs        int
	lastEsc     time.Time
	nextSample  time.Duration
	lostCore    string // "weapon", "body armour" or both: core gear the body holds (empty: none or unknown)
	choreFails  int    // failed after-death chore actions so far (restockMaxFails)
	choreGaveUp bool   // the after-death chores were given up: the recovery goes on without them
	gearFirst   bool   // the after-death chores rebuy gear before the corpse run (the gear gate would close the road)
}

// restockMaxFails is how many failed after-death chore actions end the restock: the recovery then goes on without it (the
// corpse run, the next goal) instead of retrying for ever. A paused runner does not run the chores at all (step).
var restockMaxFails = 5

// deathWait runs while the character is dead: it opens the recovery once per death and waits for the respawn.
func (r *Runner) deathWait(c control) bool {
	l := &r.loop
	now := r.e.Clock.Now()
	if l.rec == nil {
		r.openRecovery()
	}
	r.setState(StateRecovering, "Recovering after death")
	if !l.rec.policyDone {
		l.rec.policyDone = true
		r.deathPolicy(now, l.rec)
	}
	r.pressContinue(now, l.rec)
	if now.Sub(l.rec.at) > sec(r.cfg.RecoverTimeoutSec) && !l.rec.warned {
		l.rec.warned = true
		r.setError("The character did not respawn; check the game window", sec(r.cfg.ErrorRetrySec))
	}
	return false
}

// Death overlay (VERIFIED LIVE, docs/combat.md "Death"): Esc is ignored while the player mode is 0 (dying) and respawns the
// character from mode 17 on, so it is pressed only then, once per combat.EscRetryEvery. It is never pressed while the
// character is alive (that opens the game menu). Dead-state samples are logged for fixtures.
func (r *Runner) pressContinue(now time.Time, rec *recovery) {
	since := now.Sub(rec.at)
	if since >= rec.nextSample {
		rec.nextSample += time.Second
		if rec.nextSample > 20*time.Second {
			rec.nextSample = since + 10*time.Second
		}
		if s := r.LastSnapshot(); s != nil {
			var open []int
			for i, v := range s.UI {
				if v != 0 {
					open = append(open, i)
				}
			}
			r.e.Log.Info("dead", "sinceMs", since.Milliseconds(), "mode", s.Player.Mode, "life", s.Player.Life, "area", s.Player.Area,
				"x", s.Player.X, "y", s.Player.Y, "uiFlags", open, "escPresses", rec.escs)
		}
	}
	if s := r.LastSnapshot(); s == nil || !combat.CanRespawn(s.Player) || now.Sub(rec.lastEsc) < combat.EscRetryEvery {
		return
	}
	rec.lastEsc = now
	rec.escs++
	if err := r.e.In.Key("esc"); err != nil {
		r.e.Log.Warn("death overlay: Esc failed", "err", err)
		return
	}
	r.e.Log.Info("death overlay: pressed Esc to continue", "n", rec.escs, "sinceMs", since.Milliseconds())
}

// openRecovery starts the recovery record for the newest death.
func (r *Runner) openRecovery() {
	l := &r.loop
	now := r.e.Clock.Now()
	{
		prevAttempt := l.rec != nil && l.rec.attempting
		r.obMu.Lock()
		var last DeathRecord
		if lr := r.dlog.last(); lr != nil {
			last = *lr
		}
		gold, equip := r.ob.lastDeath.gold, r.ob.lastDeath.equip
		r.obMu.Unlock()
		prevTarget := time.Time{}
		if l.rec != nil {
			prevTarget = l.rec.target
		}
		l.rec = &recovery{rec: last, area: last.Area, pos: last.Pos, at: now, goldBefore: gold, equipBefore: equip}
		if prevAttempt {
			if !prevTarget.IsZero() {
				r.obMu.Lock()
				r.markCorpse(prevTarget, false, whySecondDeath)
				r.obMu.Unlock()
			}
			l.rec.tries = 1 << 20 // a second death on the way to the corpse: abort, never try again
			l.rec.why = whySecondDeath
		}
		l.trip = nil
	}
	if !l.rec.policyDone {
		l.rec.policyDone = true
		r.deathPolicy(now, l.rec)
	}
}

// deathPolicy applies the spiral breaker and the deaths-per-hour pause rule after a death.
func (r *Runner) deathPolicy(now time.Time, rec *recovery) {
	t := r.e.Tune.Bot
	unfavorable := r.deathUnfavorable(rec.area)
	r.obMu.Lock()
	inArea := r.dlog.since(now.Add(-time.Duration(t.SpiralMinutes)*time.Minute), rec.area)
	inAreaHour := r.dlog.since(now.Add(-time.Hour), rec.area)
	lastHour := r.dlog.since(now.Add(-time.Hour), 0)
	// Dying is normal and a few deaths are how a hard goal gets done: the area is only avoided once SpiralDeaths
	// (default 4) deaths fall in the window, one fewer when the area is clearly too high for the level or the
	// character died with nothing to recover with. SpiralDeaths above the default turns the breaker down on purpose.
	fast := t.SpiralDeaths
	if unfavorable {
		fast--
	}
	slow := t.SpiralDeaths * 3 / 2
	spiral := (inArea >= fast || inAreaHour >= slow) && !r.d.Plan.IsTown(rec.area)
	if spiral {
		r.skipAreaLocked(rec.area, r.banLength(), whyDeath)
		r.setReaction(rec.rec.Time, fmt.Sprintf("area banned for %d min (death spiral)", int(r.banLength().Minutes())))
		if rec.rec.Killer != "" && !rec.rec.KillerChampion { // a champion is not its base monster: no weight for the plain kind
			r.dlog.Danger[rec.rec.Killer]++
		}
		if err := r.dlog.save(r.cfg.DeathLogPath); err != nil {
			r.e.Log.Warn("death log not saved", "err", err)
		}
	}
	r.obMu.Unlock()
	if spiral {
		msg := fmt.Sprintf("Death spiral: %d deaths in %d minutes in %s (last killer: %s). Avoiding it for %d minutes.",
			inArea, t.SpiralMinutes, rec.rec.AreaName, orUnknown(rec.rec.Killer), int(r.banLength().Minutes()))
		r.e.Log.Error("death spiral", "area", rec.area, "deaths", inArea, "killer", rec.rec.Killer)
		r.emit(goals.Event{Type: goals.EvError, Message: msg, Monster: rec.rec.Killer, Area: rec.rec.AreaName, AreaID: rec.area})
		r.loop.stepArea = 0
	}
	r.applyRepeatSite(rec)
	if lastHour >= t.PauseDeathsPerHour {
		r.obMu.Lock()
		r.setReaction(rec.rec.Time, "bot paused itself (too many deaths in the hour)")
		r.obMu.Unlock()
		msg := fmt.Sprintf("Paused itself after %d deaths in the last hour. Resume when you have looked at the death log.", lastHour)
		r.mu.Lock()
		if r.goal != nil && !r.selfStop {
			r.paused, r.selfStop, r.message = true, true, msg
			if m := t.DeathPauseResumeMin; m > 0 { // 0 = wait for a Resume
				r.autoResumeAt = r.e.Clock.Now().Add(time.Duration(m) * time.Minute)
			}
			r.mu.Unlock()
			r.e.Log.Error("paused after too many deaths", "lastHour", lastHour)
			r.emit(goals.Event{Type: goals.EvError, Message: msg})
		} else {
			r.mu.Unlock()
		}
	}
}

// markCorpse records what became of the corpse stamped at. Caller holds obMu.
func (r *Runner) markCorpse(at time.Time, retrieved bool, why string) {
	for i := range r.dlog.Records {
		if rc := &r.dlog.Records[i]; rc.Time.Equal(at) {
			rc.Retrieved, rc.Abandoned, rc.Why = retrieved, !retrieved, why
			return
		}
	}
}

// banLength is how long a death spiral keeps the character out of an area.
func (r *Runner) banLength() time.Duration {
	if r.cfg.DangerBanSec > 0 {
		return sec(r.cfg.DangerBanSec)
	}
	return time.Duration(max(r.e.Tune.Bot.DangerBanMin, 1)) * time.Minute
}

// deathUnfavorable says the area was a bad bet when the character died: monster level well above clvl, or no
// potions and no gold to recover with (the latest snapshot is the respawned character, so potions and gold are what
// it has now).
func (r *Runner) deathUnfavorable(area int) bool {
	s := r.latest()
	if s == nil || s.Player == nil {
		return false
	}
	if m := r.areaMLvl(area, s.Player.Difficulty); m > 0 && m-s.Player.Level >= 3 {
		return true
	}
	healing, _, known := r.beltAndInv(s)
	return known && healing == 0 && s.Player.Gold == 0 && s.Player.Level >= r.e.Tune.Resource.GearGateLevel
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

// crowdSpotAgain: the death was in a crowd (hostiles near at least combat.crowdN) and the same area already took another
// death within 12 h. A second corpse run into the same crowd is how Soaky lost the same gear three times.
func (r *Runner) crowdSpotAgain(src DeathRecord, at time.Time) bool {
	n := r.e.Tune.Combat.CrowdN
	if n <= 0 || src.Autopsy == nil || src.Autopsy.HostilesNear < n {
		return false
	}
	r.obMu.Lock()
	defer r.obMu.Unlock()
	for i := range r.dlog.Records {
		if rc := &r.dlog.Records[i]; rc.Area == src.Area && !rc.Time.Equal(at) && rc.Time.Before(at) && at.Sub(rc.Time) <= repeatEscalateWindow {
			return true
		}
	}
	return false
}

// retrievalDecision is the corpse policy: retrieve only when the gear is worth the trip and the area is judged
// survivable, at most CorpseRetries attempts per death.
func (r *Runner) retrievalDecision(rec *recovery, snap *d2.Snapshot) (bool, string) {
	r.corpseRun.Store(true)
	defer r.corpseRun.Store(false)
	t := r.e.Tune.Bot
	now := r.e.Clock.Now()
	src := rec.rec
	worth := corpseWorth(src) // worn items plus the expected gold pile at the death spot
	if src.Unknown || (worth <= 0 && r.gearVerdict(snap).Naked) {
		// This body holds nothing (the character was already naked) or is an unknown-value record (the bot started on a
		// dead hero): the gear lies on an older one. Retrieve that first.
		r.obMu.Lock()
		g := r.dlog.gearCorpse(t.CorpseValueMin, now.Add(-gearCorpseAge), rec.rec.Time)
		if g != nil {
			src = *g
		}
		r.obMu.Unlock()
		if g != nil {
			rec.target, rec.area, rec.pos = g.Time, g.Area, g.Pos
			worth = g.CorpseValue // the older body's gold was dropped long ago
			if rec.rec.Unknown {
				r.e.Log.Info("corpse: started dead, using the older record", "at", g.Time.Format(time.RFC3339), "area", g.Area, "value", g.CorpseValue)
			}
			r.e.Log.Info("corpse: the gear is on an older body", "area", g.Area, "x", g.Pos.X, "y", g.Pos.Y, "value", g.CorpseValue, "ageMin", int(now.Sub(g.Time).Minutes()))
		}
	}
	if src.Unknown && rec.target.IsZero() {
		r.e.Log.Info("corpse: started dead and no older usable record", "area", rec.area)
	}
	if !r.cfg.Hardcore && rec.why == "" && rec.area != 0 && !r.d.Plan.IsTown(rec.area) && worth <= 0 {
		r.e.Log.Info("corpse: skipped (nothing on it)", "area", rec.area)
		return false, "corpse skipped (nothing on it)"
	}
	bossRow := r.bossCorpseWanted(src.Killer, rec.area, snap)
	switch {
	case r.cfg.Hardcore:
		// Allowed branch (owner rule 2026-12-05): what follows a death differs, no decision changes. No hardcore hero exists yet.
		return false, "hardcore: no corpse policy yet"
	case rec.why != "":
		return false, rec.why
	case t.CorpseRetries <= rec.tries:
		return false, "no retrieval attempts left"
	case rec.area == 0 || r.d.Plan.IsTown(rec.area):
		return false, "no corpse in the field"
	case worth <= 0:
		return false, "corpse holds nothing"
	case src.KillerBoss && !bossRow:
		return false, "killed by a boss"
	case t.CorpseSpotTries > 0 && r.corpseSpotRuns(rec.area, rec.pos, now) >= t.CorpseSpotTries:
		return false, fmt.Sprintf("gave up on this death spot after %d corpse runs", r.corpseSpotRuns(rec.area, rec.pos, now))
	case !bossRow && r.corpseGuardWhy(snap, rec.area) != "": // a boss row's corpse run follows the restock chores, which fill the kit the guard reads
		r.e.Log.Info(fmt.Sprintf("corpse: skipped (guarded area %d)", rec.area), "area", rec.area, "why", r.corpseGuardWhy(snap, rec.area))
		return false, "route guard closed (" + r.corpseGuardWhy(snap, rec.area) + ")"
	case !rec.target.IsZero() && r.areaMLvl(rec.area, snap.Player.Difficulty) > snap.Player.Level-2:
		return false, fmt.Sprintf("a naked character must not walk into monster level %d at clvl %d", r.areaMLvl(rec.area, snap.Player.Difficulty), snap.Player.Level)
	}
	if why := r.corpseOutOfReach(rec.area, snap); why != "" {
		return false, why
	}
	if r.banned(rec.area) {
		return retrievalAbandon("area avoided after a death spiral")
	}
	if r.crowdSpotAgain(src, rec.rec.Time) {
		return retrievalAbandon("a crowd killed it here and this area took a death in the last 12 h: not walking into it again")
	}
	r.obMu.Lock()
	recent := r.dlog.since(now.Add(-time.Duration(t.SpiralMinutes)*time.Minute), rec.area)
	r.obMu.Unlock()
	if recent >= t.SpiralDeaths-1 {
		return retrievalAbandon(fmt.Sprintf("%d recent deaths in this area", recent))
	}
	return true, fmt.Sprintf("corpse worth about %d gold, area survivable", worth)
}

// corpseOutOfReach says why the corpse area is beyond the hero's level ("" = in reach). The hero already stood there, so the
// test is survival, not the plan's farming entry level (live 2026-12-06, seed 2601: a clvl 7 Paladin abandoned its whole
// worn set in Stony Field, monster level 4 in Normal, because the plan enters it at 8). In reach: monster level at most clvl
// plus bot.corpseReachLvl; when the monster level is unknown, the plan's enter level with the same slack.
func (r *Runner) corpseOutOfReach(area int, snap *d2.Snapshot) string {
	reach := max(r.e.Tune.Bot.CorpseReachLvl, 0)
	clvl := snap.Player.Level
	if m := r.areaMLvl(area, snap.Player.Difficulty); m > 0 {
		if m > clvl+reach {
			return fmt.Sprintf("monster level %d is out of reach at clvl %d (reach +%d)", m, clvl, reach)
		}
		return ""
	}
	for _, s := range r.d.Plan.Steps[difficultyName(snap.Player.Difficulty)] {
		if s.Area == area && clvl+reach < s.EnterLvl {
			return fmt.Sprintf("area needs level %d, character is %d (reach +%d)", s.EnterLvl, clvl, reach)
		}
	}
	return ""
}

// retrievalAbandon is the answer to a death spiral, a crowd spot or recent deaths in the corpse area: abandon, a fresh game
// moves the corpse to town (corpsereset.go). The gear-first run past the area ban (knob bot.corpseSpiralRun) was retired
// 2026-12-07 with the knob at 0: no live evidence it was safe.
func retrievalAbandon(why string) (bool, string) { return false, why }

// lostCore names the core gear the body holds: the hero respawned with fewer worn items than it died with and now lacks
// a weapon (classes that need one) or body armour. UNVERIFIED that the missing piece was worn at death (only the count is
// recorded): a hero that never wore body armour reads as having lost it.
func (r *Runner) lostCore(rec *recovery, snap *d2.Snapshot) string {
	if snap == nil || snap.Player == nil || snap.Inventory == nil || equipCount(snap) >= rec.equipBefore {
		return ""
	}
	inv := snap.Inventory
	var lost []string
	if resource.NeedsWeapon(snap.Player.Class) && inv.Equipped(d2.BodyRHand) == nil && inv.Equipped(d2.BodyAltR) == nil {
		lost = append(lost, "weapon")
	}
	if inv.Equipped(d2.BodyTorso) == nil {
		lost = append(lost, "body armour")
	}
	return strings.Join(lost, " and ")
}

// corpseSpotRadius: deaths this close (subtiles) in one area count as one death spot for bot.corpseSpotTries.
const corpseSpotRadius = 20

// corpseSpotRuns counts the corpse runs made in the last 12 h to bodies in area within corpseSpotRadius of pos.
func (r *Runner) corpseSpotRuns(area int, pos input.Point, now time.Time) int {
	r.obMu.Lock()
	defer r.obMu.Unlock()
	n := 0
	for i := range r.dlog.Records {
		rc := &r.dlog.Records[i]
		if rc.Area != area || rc.CorpseRuns == 0 || now.Sub(rc.Time) > repeatEscalateWindow {
			continue
		}
		if dx, dy := rc.Pos.X-pos.X, rc.Pos.Y-pos.Y; dx*dx+dy*dy <= corpseSpotRadius*corpseSpotRadius {
			n += rc.CorpseRuns
		}
	}
	return n
}

// noteCorpseRun counts one corpse run on the death record stamped at.
func (r *Runner) noteCorpseRun(at time.Time) {
	r.obMu.Lock()
	defer r.obMu.Unlock()
	for i := range r.dlog.Records {
		if rc := &r.dlog.Records[i]; rc.Time.Equal(at) {
			rc.CorpseRuns++
			return
		}
	}
}

// ownedCount is the worn plus carried (pack) items: a corpse taken while the slots hold rebought gear puts its items in the
// pack (UNVERIFIED for d2d), so a gear-first run counts both.
func ownedCount(s *d2.Snapshot) int {
	if s == nil || s.Inventory == nil {
		return 0
	}
	return len(s.Inventory.Container(d2.ContEquipment)) + len(s.Inventory.Container(d2.ContInventory))
}

// bossCorpseWanted: the encounter row of the boss that killed the hero says to go back for the corpse (data, card
// bossbehaviour; knob boss.behaviour 0 keeps the old "killed by a boss: leave it" rule).
func (r *Runner) bossCorpseWanted(killer string, area int, snap *d2.Snapshot) bool {
	if r.e.Tune.Boss.Behaviour == 0 || snap == nil || snap.Player == nil {
		return false
	}
	h := boss.Hero{Class: strings.ToLower(snap.Player.Class.String()), Melee: MeleeTank(snap.Player.Class), Hardcore: r.Mode().Mode == Hardcore}
	return boss.CorpseRetrieveOn(killer, h) || boss.CorpseRetrieveAt(area, h)
}

// whyResetFirst is the death record's reason while the corpse is fetched in the fresh game's town.
const whyResetFirst = "reset first: corpse fetched in town"

// resetFirst: the backend can start a fresh game and click the corpse in town, and this
// death leaves a corpse worth chasing (own body, softcore, field area). The original order is kept otherwise.
func (r *Runner) resetFirst(rec *recovery) bool {
	if r.d.Cycler == nil || r.d.CorpseTake == nil {
		return false
	}
	if !canNewGame(r.d.Cycler) {
		// Live 2026-12-30 (corpse.stonyfield.death-retrieve): the attached d2d cannot restart, the reset abandoned the body.
		r.e.Log.Info("corpse: reset first skipped, the backend cannot start a fresh game; fetching the body in the field")
		return false
	}
	if rec.target.IsZero() {
		return r.corpseWorthChasing(rec)
	}
	return r.olderBodyChasing(rec)
}

// olderBodyChasing (card corpseolder, finding F5): a second death left an empty newest body and the gear lies on an older one
// (retrievalDecision picked it: naked hero, unretrieved, worth the value floor, younger than gearCorpseAge). The town pickup
// does not walk the field, so the area guards of the field run do not apply; only softcore, a field area and the retry knob do.
func (r *Runner) olderBodyChasing(rec *recovery) bool {
	return !r.cfg.Hardcore && !rec.target.IsZero() && rec.area != 0 && !r.d.Plan.IsTown(rec.area) && r.e.Tune.Bot.CorpseRetries > 0
}

// finishRecovery runs once the character is alive again: decide on the corpse, restock (poverty mode when the gear
// is gone for good), retrieve at most once, then record what the death cost.
func (r *Runner) finishRecovery(ctx context.Context, snap *d2.Snapshot, c control) bool {
	l := &r.loop
	rec := l.rec
	rec.respawned = true
	if rec.warned {
		r.mu.Lock()
		r.errorUntil = time.Time{}
		r.mu.Unlock()
	}
	if !rec.decided {
		rec.decided = true
		rec.retrieve, rec.why = r.retrievalDecision(rec, snap)
		if c.goal == nil {
			rec.retrieve, rec.why = false, "no goal"
		}
		if rec.retrieve && !rec.gearFirst {
			// The gear gate closes every road but the first field to a hero without a weapon or body armour (live 2026-12-06:
			// "area not allowed now: Cold Plains (3): no weapon ... only the first field is open" ended a corpse run at once):
			// rebuy first, then fetch the body. The gate itself is not loosened.
			if lost := r.lostCore(rec, snap); lost != "" && r.gearVerdict(snap).Gated {
				rec.lostCore, rec.gearFirst = lost, true
			}
		}
		r.e.Log.Info("corpse decision", "retrieve", rec.retrieve, "why", rec.why, "area", rec.area, "x", rec.pos.X, "y", rec.pos.Y,
			"value", rec.rec.CorpseValue, "naked", r.gearVerdict(snap).Naked, "older", !rec.target.IsZero(), "gearFirst", rec.gearFirst, "lost", rec.lostCore)
	}
	first := r.resetFirst(rec)
	if first {
		// Reset-first (card corpseorder): the chores run after the pickup in the new game, the field run and the death-spot gold
		// sweep never run (the field run took the body 0 of 142 times, live 2026-12-18), and no poverty plan runs before the pickup.
		rec.retrieve, rec.why = false, whyResetFirst
		r.e.Log.Info("corpse: reset first", "area", rec.area, "worn", equipCount(snap), "before", rec.equipBefore)
	}
	lost := equipCount(snap) < rec.equipBefore
	if !first && snap.Player.InTown() && !rec.choreGaveUp {
		plan := r.fullChores("after death") // heals and restocks potions before any corpse run
		if rec.gearFirst {
			plan.Poverty, plan.GearTier = true, r.e.Tune.Bot.PovertyTier
			plan.Reason = "gear-first town trip before the corpse run"
			r.e.Log.Info("corpse: gear-first town trip", "lost", rec.lostCore, "area", rec.area)
		} else if !rec.retrieve && lost {
			plan.Poverty, plan.GearTier = true, r.e.Tune.Bot.PovertyTier
			plan.Reason = "poverty rebuild after death"
		}
		r.setWhy(WhyAfterDeath)
		if !r.do(ctx, c, StateRecovering, "Restocking after death", sec(r.cfg.TownTimeoutSec), "post-death chores", func(ctx context.Context) error {
			_, err := r.townChores(ctx, plan)
			return err
		}) {
			if ctx.Err() == nil {
				rec.choreFails++
				if rec.choreFails >= restockMaxFails {
					rec.choreGaveUp = true
					r.e.Log.Warn("restock after death given up: the chores kept failing", "fails", rec.choreFails, "gold", snap.Player.Gold)
				}
			}
			return true
		}
	}
	retrieved := false
	if rec.retrieve {
		tries := max(r.e.Tune.Bot.CorpseRetries, 1)
		lostN := max(rec.equipBefore-equipCount(snap), 1)
		runAt := rec.rec.Time
		if !rec.target.IsZero() {
			runAt = rec.target
		}
		for try := 1; try <= tries && !retrieved; try++ {
			if !r.healBeforeRetry(ctx, c, try, tries) {
				break
			}
			rec.tries++
			rec.attempting = true
			// Counted from just before the run: the after-death chores may already have equipped rebought or stashed gear
			// (live 2026-12-06: equipBefore 0 at the respawn, 2 after the chores, the failed run read as a retrieval and the
			// body was never reset to town).
			pre := r.latest()
			before, ownedBefore := equipCount(pre), ownedCount(pre)
			r.noteCorpseRun(runAt)
			r.e.Log.Info("corpse: retrieving", "try", try, "of", tries, "area", rec.area, "gearFirst", rec.gearFirst)
			r.setWhy(WhyDeathCorpse)
			ok := r.do(ctx, c, StateRecovering, "Retrieving the corpse", sec(r.cfg.TravelTimeoutSec), "corpse", func(ctx context.Context) error {
				return r.retrieveCorpse(ctx, rec.area, rec.pos)
			})
			if s := r.poll(); s != nil && isDead(s.Player) {
				return true // died on the way: the new recovery sees attempting and never retries
			}
			rec.attempting = false
			if s := r.latest(); s != nil {
				retrieved = (equipCount(s) > before || (rec.gearFirst && ownedCount(s) >= ownedBefore+lostN))
				r.e.Log.Info("corpse attempt", "ok", ok, "retrieved", retrieved, "equipBefore", before, "equipAfter", equipCount(s),
					"ownedBefore", ownedBefore, "ownedAfter", ownedCount(s), "try", try)
			}
			if ctx.Err() != nil {
				break
			}
		}
		if !retrieved {
			rec.why = whyRetrievalFailed
			if s := r.latest(); s != nil && equipCount(s) < rec.equipBefore {
				plan := r.fullChores("poverty rebuild after failed retrieval")
				plan.Poverty, plan.GearTier = true, r.e.Tune.Bot.PovertyTier
				l.trip = &trip{plan: plan, returnTo: fieldArea(s.Player), emergency: true}
				r.setLastTrip(r.e.Clock.Now())
			}
		}
	}
	if !first {
		r.sweepDeathGold(ctx, c, rec)
	}
	if !retrieved && (first || (rec.target.IsZero() && r.corpseWorthChasing(rec))) {
		r.resetForCorpse(ctx, r.latest(), rec.why, first, rec.equipBefore)
	}
	now := r.e.Clock.Now()
	r.obMu.Lock()
	var gold, equip int
	if s := r.ob.lastSnap; s != nil && s.Player != nil && s.State == d2.StateInGame {
		gold = s.Player.Gold
		equip = equipCount(s)
		r.baselineItems(s) // recovered or rebought gear is not a drop
	}
	if !rec.target.IsZero() {
		why := rec.why
		if retrieved {
			why = "retrieved after a later death"
		}
		r.markCorpse(rec.target, retrieved, why)
	}
	if lr := r.dlog.last(); lr != nil && lr.Time.Equal(rec.rec.Time) {
		lr.Retrieved, lr.Abandoned = retrieved && rec.target.IsZero(), !retrieved || !rec.target.IsZero()
		lr.Why = rec.why
		lr.CostGold = max(rec.goldBefore-gold, 0)
		lr.CostItems = max(rec.equipBefore-equip, 0)
		lr.CostSeconds = int(now.Sub(rec.at) / time.Second)
		if err := r.dlog.save(r.cfg.DeathLogPath); err != nil {
			r.e.Log.Warn("death log not saved", "err", err)
		}
	}
	r.obMu.Unlock()
	l.rec = nil
	l.needBuff = true
	r.setLastTrip(now)
	l.pendingErr = ""
	return true
}

// sweepDeathGold takes the gold pile the death left behind (see goldsweep.go). A corpse run that reached the spot
// already walked onto the nearest pile and only needs the leftovers; otherwise the bot goes back to the death spot from
// town when sweepDecision allows it. A carried purse above the stash keep line then sends the bot to the stash.
func (r *Runner) sweepDeathGold(ctx context.Context, c control, rec *recovery) {
	s := r.latest()
	if s == nil || s.Player == nil || c.goal == nil || isDead(s.Player) {
		return
	}
	d := rec.rec
	there := rec.retrieve && rec.target.IsZero() && rec.why != whyRetrievalFailed
	if rec.retrieve && !there {
		return // an older body or a failed corpse run: not worth a second try
	}
	if !there {
		if ok, why := r.sweepDecision(rec, s); !ok {
			r.e.Log.Info("death: gold sweep skipped", "why", why, "area", d.Area)
			return
		} else if !s.Player.InTown() {
			return
		}
	}
	before := s.Player.Gold
	r.setWhy(WhyDeathGold)
	r.do(ctx, c, StateRecovering, "Sweeping the death spot for gold", sec(r.cfg.TravelTimeoutSec), "gold sweep", func(ctx context.Context) error {
		return r.goldSweep(ctx, d.Area, d.Pos, there)
	})
	after := before
	if n := r.poll(); n != nil && n.Player != nil {
		after = n.Player.Gold
	}
	picked := max(after-before, 0)
	r.e.Log.Info(fmt.Sprintf("death: gold sweep area=%d picked=+%d gold (carried %d -> %d)", d.Area, picked, before, after), "expected", expectedPile(d))
	r.obMu.Lock()
	r.noteGoldRecovered(d.Time, picked)
	r.obMu.Unlock()
	if p := r.latest(); p != nil && p.Player != nil && !isDead(p.Player) {
		keep := r.e.Tune.Town.StashGoldBase + p.Player.Level*r.e.Tune.Town.StashGoldPerLvl
		if excess := p.Player.Gold - keep; excess >= max(keep, 500) && r.loop.trip == nil && !p.Player.InTown() {
			r.loop.trip = &trip{plan: r.fullChores("bank swept gold"), returnTo: fieldArea(p.Player)}
			r.setLastTrip(r.e.Clock.Now())
		}
	}
}

// corpseWorthChasing: the body holds something and the game can move it (softcore, a death in the field).
// A hardcore hero has no corpse to chase: a consequence of death, the one branch the owner rule 2026-12-05 allows.
func (r *Runner) corpseWorthChasing(rec *recovery) bool {
	return !r.cfg.Hardcore && rec.area != 0 && !r.d.Plan.IsTown(rec.area) && corpseWorth(rec.rec) > 0 && rec.why != "corpse holds nothing" &&
		r.e.Tune.Bot.CorpseRetries > 0
}

// corpseGuardWhy is areaGuardWhy for the corpse decision, which runs at the respawn before the after-death chores: a refusal
// for the kit alone (potions, portal) is left to those chores, which heal and restock first; gotoDeathArea asks the full
// guard again when the run sets out, so the guard itself is unchanged. Level and merc refusals stand.
func (r *Runner) corpseGuardWhy(s *d2.Snapshot, a int) string {
	why := r.areaGuardWhy(s, a)
	if why == "" {
		return ""
	}
	if w := r.guardWorld(s); w != nil {
		switch {
		case task.RouteGuarded(task.Area(a)) && why == task.RouteKitWhy(*w):
			return ""
		case task.TowerGuarded(task.Area(a)) && why == task.TowerKitWhy(*w):
			return ""
		}
	}
	return why
}

// healBeforeRetry readies a corpse try (cards corpseretry3 and corpseretry4), the first one included: a chickened or failed try
// used to leave the next one starting at 4/40 life and chickening within milliseconds (lab rerun 2026-12-31, three tries in one
// second). On the attached backend a chicken "relaunch" does not reach town, so the hero can also stand hurt in the field. A
// hurt hero in the field walks to its act town first (a walk to town is always allowed, routeAllowed), then gets a heal-only
// visit. False means the hero is still below the resume line, or town was not reachable, so the remaining tries would only
// repeat the chicken. A healthy hero costs no extra step.
func (r *Runner) healBeforeRetry(ctx context.Context, c control, try, tries int) bool {
	s := r.poll()
	if s == nil || s.Player == nil || !r.belowResume(s.Player) {
		return true
	}
	if !s.Player.InTown() {
		area := s.Player.Area
		town := r.actTownOf(area)
		r.e.Log.Info("corpse: hurt in the field, going to town before the next try", "try", try, "of", tries,
			"life", s.Player.Life, "maxLife", s.Player.MaxLife, "area", area, "town", town)
		if town != 0 {
			r.do(ctx, c, StateRecovering, "Walking to town to heal before the corpse retry", sec(r.cfg.TravelTimeoutSec), "corpse retry town", func(ctx context.Context) error {
				return r.travelTo(ctx, town)
			})
		}
		s = r.poll()
		if s == nil || s.Player == nil {
			return false
		}
		if !s.Player.InTown() {
			if ctx.Err() == nil {
				r.e.Log.Info("corpse: later tries skipped, hurt in the field and town not reachable", "try", try, "of", tries,
					"life", s.Player.Life, "maxLife", s.Player.MaxLife, "area", s.Player.Area)
			}
			return false
		}
		if !r.belowResume(s.Player) {
			return ctx.Err() == nil
		}
	}
	r.e.Log.Info("corpse: healing before the next try", "try", try, "of", tries, "life", s.Player.Life, "maxLife", s.Player.MaxLife)
	plan := ChorePlan{Heal: true, Reason: "heal before the next corpse try", GoldFloor: r.e.Tune.Bot.GoldFloor}
	r.do(ctx, c, StateRecovering, "Healing before the corpse retry", sec(r.cfg.TownTimeoutSec), "corpse retry heal", func(ctx context.Context) error {
		_, err := r.townChores(ctx, plan)
		return err
	})
	s = r.poll()
	if s == nil || s.Player == nil || !r.belowResume(s.Player) {
		return ctx.Err() == nil
	}
	r.e.Log.Info("corpse: later tries skipped, life still below the resume line after the heal", "try", try, "of", tries,
		"life", s.Player.Life, "maxLife", s.Player.MaxLife, "resumeLine", r.resumeLifePct())
	return false
}
