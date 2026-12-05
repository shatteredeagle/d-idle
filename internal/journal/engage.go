package journal

import "time"

// The engagement journal (docs/journal.md, card fighttrace): why the attack loop yielded, switched target, declined to
// attack or was pre-empted, written on change only. Log only.
const (
	EvEngage = "engage" // one yield point of the attack loop: code, mon, dist, hostiles, hp, skill (+ per-code detail)
	EvFight  = "fight"  // the envelope of one Clear/Kill: phase=start|end
)

// Reason codes of an engage line (field "code"). The set is closed: docs/journal.md lists each with its meaning.
const (
	CodeTargetAcquired  = "target_acquired"
	CodeTargetSwitch    = "target_switch"
	CodeTargetLost      = "target_lost"
	CodeTargetDead      = "target_dead"
	CodeNoLOS           = "no_los"
	CodeOutOfRange      = "out_of_range"
	CodeNeverInRange    = "never_in_range_filter"
	CodeImmuneSkip      = "immune_skip"
	CodeDangerSkip      = "danger_skip"
	CodePreemptedBy     = "preempted_by" // field "family" says by whom
	CodeCastFailed      = "cast_failed"  // field "reason": no_effect, no_mana, out_of_range
	CodeStand           = "stand"        // the loop chose to stand and cast
	CodeKite            = "kite"         // the loop chose to step back
	CodeMercEngagedSkip = "merc_engaged_skip"
	CodeWaitCooldown    = "wait_cooldown"
	CodeAnimLock        = "anim_lock"
	CodeAttack          = "attack"      // attacks issued since the last attack line (rate limited, carries n)
	CodeIdle            = "idle"        // an idle-with-hostiles stretch ended: ms, cause
	CodeNoProgress      = "no_progress" // an extra skip reason of the fight loop (see the doc)
	CodeTimeCap         = "time_cap"
	CodeNoSkill         = "no_skill"
	CodeNoTarget        = "no_target" // hostiles near, none left in scope
)

// Families of a preempted_by line (field "family").
const (
	FamSurvive    = "survive"
	FamChores     = "chores"
	FamClaim      = "claim"
	FamPlayer     = "player"
	FamLoot       = "loot"
	FamPotion     = "potion"
	FamTown       = "town"
	FamKite       = "kite"
	FamReposition = "reposition"
	FamGoalHook   = "goal_hook"
	FamWalk       = "walk"
	FamUpkeep     = "upkeep" // curse, buff, summon, aura upkeep
	FamRest       = "rest"   // resource policy: rest, back-off, wait for mana
)

// Engage tuning: identical consecutive codes for one target are written at most once per EngageGap of bot clock, and a
// fight writes at most EngageCap lines; the rest are counted (field "suppressed" of the fight end).
const (
	EngageGap = 500 * time.Millisecond
	EngageCap = 400
)

// Limiter rate-limits journal lines by key and caps their number. The zero value is not usable: use NewLimiter.
type Limiter struct {
	gap        time.Duration
	max        int
	last       map[string]time.Time
	written    int
	suppressed int
}

// NewLimiter returns a limiter allowing one line per key per gap and max lines in all (max <= 0: no cap).
func NewLimiter(gap time.Duration, max int) *Limiter {
	return &Limiter{gap: gap, max: max, last: map[string]time.Time{}}
}

// Allow says whether a line with this key may be written at now, and counts it as written or suppressed.
func (l *Limiter) Allow(now time.Time, key string) bool {
	if t, ok := l.last[key]; ok && now.Sub(t) < l.gap {
		l.suppressed++
		return false
	}
	if l.max > 0 && l.written >= l.max {
		l.suppressed++
		return false
	}
	l.last[key] = now
	l.written++
	return true
}

// Suppressed is the number of lines Allow refused.
func (l *Limiter) Suppressed() int { return l.suppressed }

// Written is the number of lines Allow let through.
func (l *Limiter) Written() int { return l.written }
