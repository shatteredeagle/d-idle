package bot

import (
	"context"
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/telemetry"
)

// Save points. The game writes the .d2s only on Save and Exit, never on area changes (V: SAVECHECK on i5, docs/
// soak-analysis.md 6c), so a crash or kill -9 loses all XP, items, gold and quest progress since the character
// entered the game. Every game entry (first start, re-entry, recycle, farm NewGame, fresh-game leveling) is
// the last save to the observer (ob.inGameAt, which also resets savedExp and so the xpRisk/XPLOSS figures); a long
// game in town gets a planned Save and Exit and re-entry of the same character.
const (
	savePointRetry      = 5 * time.Minute // wait after a failed save point
	savePointAfterDeath = 2 * time.Minute
	savePointMinLife    = 50 // percent
)

// savePointDue reports whether a save point may run now, and why not when it may not. Pure given the observer
// times, so the guards are unit-tested without a loop.
func (r *Runner) savePointDue(s *d2.Snapshot, c control, now time.Time) (bool, string) {
	return r.savePointDueFor(s, c, now, r.savePointInPlace())
}

// savePointInPlace reports whether a save point writes the file through d2d instead of leaving the game.
func (r *Runner) savePointInPlace() bool {
	return r.e.Tune.Bot.SavePointInPlace > 0 && r.d.Saver != nil
}

// corpseOutstanding names an unretrieved corpse that a game restart could cost, or "". An offline character keeps only its
// oldest corpse across a restart (U: docs/sme/audit-bot-vs-human.md X1), so no planned relaunch while one is worth fetching.
// Called with obMu held.
func (r *Runner) corpseOutstanding(now time.Time) string {
	if r.loop.rec != nil || r.corpseRun.Load() {
		return "recovering from a death"
	}
	if pending, _, _, _ := r.corpseTown.get(); pending {
		return "corpse pending in town"
	}
	if r.dlog != nil && r.dlog.gearCorpse(r.e.Tune.Bot.CorpseValueMin, now.Add(-gearCorpseAge), time.Time{}) != nil {
		return "corpse not retrieved"
	}
	return ""
}

// riskDeferred reports whether the adaptive spacing keeps a save point waiting: the age is below the cap and the xp at
// risk is under the share of the level's xp span. Unknown span (level 99, no table) never defers.
func (r *Runner) riskDeferred(level int, age time.Duration, risk int64) bool {
	t := r.e.Tune.Bot
	if t.SavePointRiskPct <= 0 || t.SavePointCapMin <= t.SavePointMin || age >= time.Duration(t.SavePointCapMin)*time.Minute {
		return false
	}
	lo, ok1 := telemetry.DefaultExpForLevel(level)
	hi, ok2 := telemetry.DefaultExpForLevel(level + 1)
	if !ok1 || !ok2 || hi <= lo {
		return false
	}
	return risk*100 < int64(hi-lo)*int64(t.SavePointRiskPct)
}

func (r *Runner) savePointDueFor(s *d2.Snapshot, c control, now time.Time, inPlace bool) (bool, string) {
	every := time.Duration(r.e.Tune.Bot.SavePointMin) * time.Minute
	if every <= 0 {
		return false, "off"
	}
	l := &r.loop
	if r.d.Cycler == nil {
		return false, "no cycler"
	}
	if s == nil || s.Player == nil || !s.Player.InTown() || isDead(s.Player) {
		return false, "not in town"
	}
	if l.trip != nil {
		return false, "trip in progress"
	}
	if s.UI.BlockingPanelOpen() {
		return false, "panel open"
	}
	if s.Player.LifePct() < savePointMinLife {
		return false, "low life"
	}
	if r.hostileNear(s, r.e.Tune.Bot.ClearRadius) > 0 {
		return false, "hostile near"
	}
	if now.Before(l.saveNext) {
		return false, "backoff"
	}
	if !inPlace && c.spec.camp != nil && len(l.task.pseudo) > 0 {
		return false, "mid quest step" // staff placed, book read ...: that memory is per game
	}
	r.obMu.Lock()
	entered, lastDeath, rec := r.ob.inGameAt, r.ob.lastDeathAt, r.loop.rec
	corpse := ""
	if !inPlace {
		corpse = r.corpseOutstanding(now)
	}
	r.obMu.Unlock()
	if rec != nil {
		return false, "recovering from a death"
	}
	if corpse != "" {
		return false, corpse
	}
	if !lastDeath.IsZero() && now.Sub(lastDeath) < savePointAfterDeath {
		return false, "recent death"
	}
	if entered.IsZero() || now.Sub(entered) < every {
		return false, "too soon"
	}
	// Nothing earned since the last entry means nothing to save. Without this a game that cannot progress re-entered
	// every few wall seconds (virtual minutes pass in pauses and waits): 789 save points in Gate 2 seed 13.
	r.obMu.Lock()
	risk := r.ob.xpAtRiskLocked(r.d.SavedExp)
	r.obMu.Unlock()
	if risk <= 0 {
		return false, "nothing to save"
	}
	if r.riskDeferred(s.Player.Level, now.Sub(entered), risk) {
		return false, "low risk"
	}
	if r.d.DiskLow != nil && r.d.DiskLow() {
		return false, "disk low"
	}
	return true, ""
}

// savePointStep leaves and re-enters the game when a save point is due. It reports true when it acted. It is
// out-of-game work like a recycle: failures only back off, they never feed the failsafe ladder or the re-entry
// pause (noteReentry), and the minute line does not count the new game as a restart.
func (r *Runner) savePointStep(ctx context.Context, s *d2.Snapshot, c control) bool {
	now := r.e.Clock.Now()
	inPlace := r.savePointInPlace()
	if ok, _ := r.savePointDueFor(s, c, now, inPlace); !ok {
		return false
	}
	l := &r.loop
	l.saveNext = now.Add(savePointRetry)
	r.logXPAtRisk("save point")
	if inPlace {
		r.savePointSaveInPlace(s, now)
		return true
	}
	r.e.Log.Info("save point: saving and re-entering the game", "level", s.Player.Level)
	r.noteRelaunch(RelaunchSavePoint, fmt.Sprintf("level=%d", s.Player.Level))
	r.obMu.Lock()
	r.ob.plannedGames++
	r.obMu.Unlock()
	diff := difficultyName(s.Player.Difficulty)
	err, _ := r.runAction(ctx, c.gen, StateRecovering, "Save point: saving the game", sec(r.cfg.TownTimeoutSec), r.oogRun(func(ctx context.Context) error {
		return r.d.Cycler.NewGame(ctx, diff)
	}))
	if err != nil {
		if ctx.Err() == nil {
			r.e.Log.Warn("save point failed; trying again later", "err", err, "retry", savePointRetry)
		}
		r.obMu.Lock()
		r.ob.plannedGames-- // no new game came of it
		r.obMu.Unlock()
		return true
	}
	r.syncTaskGame()
	// The relaunch is a new game. d2d has no menu poll, so the observer's newGames does not move and syncGames cannot
	// forget: the old cleared set made noTarget start a second game right after this one (215 of 249 save points, run ND6110).
	r.forgetGame()
	return true
}

// savePointSaveInPlace writes the character file through the d2d save verb and moves the save baseline to now, as a game
// entry would: no restart, no per-game state lost. A failure only backs off (saveNext is already set).
func (r *Runner) savePointSaveInPlace(s *d2.Snapshot, now time.Time) {
	if err := r.saveVerb(); err != nil {
		r.e.Log.Warn("save point: in-place save failed; trying again later", "err", err, "retry", savePointRetry)
		return
	}
	r.obMu.Lock()
	age := now.Sub(r.ob.inGameAt)
	r.ob.inGameAt, r.ob.savedExp = now, r.ob.exp
	r.ob.savesInPlace++
	r.obMu.Unlock()
	r.e.Log.Info("save point: saved in place", "level", s.Player.Level, "ageMin", int(age.Minutes()))
}
