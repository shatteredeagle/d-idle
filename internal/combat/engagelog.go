package combat

import (
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/journal"
)

// The engagement journal of the fight loop (docs/journal.md "Engagement journal", card fighttrace). Log only: it reads
// what the loop already has (snapshot, targets, the fight state) and writes `journal ev=engage|fight` lines on change,
// rate limited per code and target with a cap per fight. Nothing here feeds back into a decision.

// engageRT is the per-fight state of the journal.
type engageRT struct {
	lim      *journal.Limiter
	fight    int64 // start of the fight in ms of bot clock; ties the lines of one fight together
	cur      uint32
	curName  string
	curDist  int
	hostiles int // hostiles in cast range on the latest tick
	hp       int
	skill    string
	attacks  int // attacks issued
	pendAtk  int // attacks since the last attack line
	switches int
	deaths   int

	prevAt     time.Time
	prevInRng  int
	prevCasts  int
	idle       time.Duration // idle with hostiles in cast range, whole fight
	idleRun    time.Duration // the current stretch
	cause      string        // latest yield code since the last attack
	idleCauses map[string]time.Duration
}

func newEngageRT() *engageRT {
	return &engageRT{lim: journal.NewLimiter(journal.EngageGap, journal.EngageCap), idleCauses: map[string]time.Duration{}}
}

// idleLine is the shortest idle stretch that gets its own line.
const idleLine = time.Second

func vt(t time.Time) int64 { return t.UnixMilli() }

func tier(tg *Target) string {
	switch {
	case tg.Boss:
		return "boss"
	case tg.Champion:
		return "champion"
	case tg.Elite:
		return "elite"
	}
	return "normal"
}

// eng writes one engage line. sub distinguishes lines of one code that must not suppress each other (the family of a
// preempt, the reason of a failed cast). tg may be nil: the current target is named then.
func (f *Fighter) eng(st *fightState, code, sub string, tg *Target, kv ...any) {
	e := st.eg
	if e == nil {
		return
	}
	now := f.now()
	id := e.cur
	if tg != nil {
		id = tg.Unit.ID
	}
	if code != journal.CodeAttack && code != journal.CodeIdle {
		e.cause = code
		if sub != "" {
			e.cause += ":" + sub
		}
	}
	key := code + "|" + sub + "|" + itoa(id)
	if !e.lim.Allow(now, key) {
		return
	}
	a := []any{"code", code, "fight", e.fight, "vtMs", vt(now), "hostiles", e.hostiles, "hp", e.hp}
	if tg != nil {
		a = append(a, "id", tg.Unit.ID, "mon", tg.Name, "cls", tg.Unit.Class, "tier", tier(tg), "dist", int(tg.Dist))
		if m := tg.Affixes.String(); m != "" && m != "none" {
			a = append(a, "mods", m)
		}
	} else if e.cur != 0 {
		a = append(a, "id", e.cur, "mon", e.curName, "dist", e.curDist)
	}
	if e.skill != "" {
		a = append(a, "skill", e.skill)
	}
	f.log().Info(journal.Msg, journal.KV(journal.EvEngage, append(a, kv...)...)...)
}

func itoa(n uint32) string {
	if n == 0 {
		return "0"
	}
	var b [10]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// egStart opens the fight envelope.
func (f *Fighter) egStart(st *fightState, snap *d2.Snapshot) {
	st.eg = newEngageRT()
	e := st.eg
	now := f.now()
	e.fight = vt(now)
	e.prevAt = now
	p := snap.Player
	e.hp = pct(p.Life, p.MaxLife)
	f.log().Info(journal.Msg, journal.KV(journal.EvFight, "phase", "start", "fight", e.fight, "vtMs", vt(now), "hero", p.Class.String(),
		"level", p.Level, "area", p.Area, "hp", e.hp)...)
}

// egTick runs once per loop iteration, right after the hostiles are read: it books idle-with-hostiles time (hostiles in
// cast range and no attack since the previous tick) and notices the current target dying or leaving.
func (f *Fighter) egTick(st *fightState, snap *d2.Snapshot, hs []Target) {
	e := st.eg
	if e == nil {
		return
	}
	now := f.now()
	p := snap.Player
	e.hp = pct(p.Life, p.MaxLife)
	rng := float64(f.castRange(p))
	n := 0
	var cur *Target
	for i := range hs {
		h := &hs[i]
		if h.Dist <= rng && !h.Avoid && !st.blacklist[h.Unit.ID] {
			n++
		}
		if h.Unit.ID == e.cur {
			cur = h
			e.curDist = int(h.Dist)
		}
	}
	if dt := now.Sub(e.prevAt); dt > 0 {
		dt = min(dt, 2*time.Second)
		if e.prevInRng > 0 && st.casts == e.prevCasts {
			e.idle += dt
			e.idleRun += dt
			e.idleCauses[causeKey(e.cause)] += dt
		} else if e.idleRun > 0 {
			f.egIdleEnd(st)
		}
	}
	e.prevAt, e.prevInRng, e.prevCasts, e.hostiles = now, n, st.casts, n
	if e.cur != 0 && cur == nil {
		code := journal.CodeTargetLost
		for i := range snap.Monsters {
			if snap.Monsters[i].ID == e.cur && !snap.Monsters[i].Alive() {
				code = journal.CodeTargetDead
				e.deaths++
			}
		}
		f.eng(st, code, "", nil)
		e.cur = 0
	}
}

func causeKey(c string) string {
	if c == "" {
		return "none"
	}
	return c
}

// egIdleEnd closes an idle stretch; stretches under a second are only counted in the total.
func (f *Fighter) egIdleEnd(st *fightState) {
	e := st.eg
	run := e.idleRun
	e.idleRun = 0
	if run >= idleLine {
		f.eng(st, journal.CodeIdle, "", nil, "ms", run.Milliseconds(), "cause", causeKey(e.cause))
	}
}

// egTarget notes the target the loop picked this tick: acquired, or switched away from a living one.
func (f *Fighter) egTarget(st *fightState, tg Target) {
	e := st.eg
	if e == nil || e.cur == tg.Unit.ID {
		return
	}
	if e.cur != 0 {
		e.switches++
		f.eng(st, journal.CodeTargetSwitch, itoa(tg.Unit.ID), &tg, "from", e.cur, "from_mon", e.curName)
	} else {
		f.eng(st, journal.CodeTargetAcquired, "", &tg)
	}
	e.cur, e.curName, e.curDist = tg.Unit.ID, tg.Name, int(tg.Dist)
}

// egAttack counts one attack cast and writes the (rate limited) attack line that gives the timeline its ticks.
func (f *Fighter) egAttack(st *fightState, skill string) {
	e := st.eg
	if e == nil {
		return
	}
	if e.idleRun > 0 {
		f.egIdleEnd(st)
	}
	e.attacks++
	e.pendAtk++
	e.skill = skill
	e.cause = ""
	if e.lim.Allow(f.now(), "attack|"+itoa(e.cur)) {
		a := []any{"code", journal.CodeAttack, "fight", e.fight, "vtMs", vt(f.now()), "n", e.pendAtk, "hostiles", e.hostiles, "hp", e.hp, "skill", skill}
		if e.cur != 0 {
			a = append(a, "id", e.cur, "mon", e.curName, "dist", e.curDist)
		}
		f.log().Info(journal.Msg, journal.KV(journal.EvEngage, a...)...)
		e.pendAtk = 0
	}
}

// egEnd closes the envelope with the totals.
func (f *Fighter) egEnd(st *fightState, res ClearResult, end string) {
	e := st.eg
	if e == nil {
		return
	}
	if e.idleRun > 0 {
		f.egIdleEnd(st)
	}
	var causes []any
	for _, k := range sortedKeys(e.idleCauses) {
		causes = append(causes, k+"="+itoa(uint32(e.idleCauses[k].Milliseconds())))
	}
	now := f.now()
	f.log().Info(journal.Msg, journal.KV(journal.EvFight, "phase", "end", "fight", e.fight, "vtMs", vt(now), "dur", now.Sub(time.UnixMilli(e.fight)).Milliseconds(),
		"kills", res.Kills, "attacks", e.attacks, "switches", e.switches, "idleMs", e.idle.Milliseconds(), "idleBy", joinAny(causes), "maxHostiles", st.maxHostiles,
		"lines", e.lim.Written(), "suppressed", e.lim.Suppressed(), "end", end, "hp", e.hp)...)
}

func joinAny(a []any) string {
	s := make([]string, len(a))
	for i, v := range a {
		s[i] = v.(string)
	}
	return strings.Join(s, ",")
}

// decisionCode maps the act of a non-casting engage tick (decision()) to a journal code and, for a preempt, its family.
func decisionCode(act, why string) (code, sub string) {
	switch act {
	case "dodge", "sidestep", "keep-range", "curse-retreat":
		return journal.CodePreemptedBy, journal.FamKite
	case "kite":
		return journal.CodeKite, ""
	case "approach", "move":
		return journal.CodePreemptedBy, journal.FamReposition
	case "mark", "class":
		return journal.CodePreemptedBy, journal.FamUpkeep
	case "wait":
		switch why {
		case "cast gap":
			return journal.CodeAnimLock, ""
		case "aim refused":
			return journal.CodeNoLOS, "aim"
		}
		return journal.CodeWaitCooldown, ""
	}
	return "", ""
}

// ignoreCode maps an ignore reason to a journal code.
func ignoreCode(why IgnoreReason) string {
	switch why {
	case IgnoreImmune:
		return journal.CodeImmuneSkip
	case IgnoreAvoid:
		return journal.CodeDangerSkip
	case IgnoreNoShot:
		return journal.CodeNeverInRange
	case IgnoreUnreachable:
		return journal.CodeNoLOS
	case IgnoreApproaches:
		return journal.CodeOutOfRange
	case IgnoreNoProgress:
		return journal.CodeNoProgress
	case IgnoreTime:
		return journal.CodeTimeCap
	case IgnoreNoSkill:
		return journal.CodeNoSkill
	}
	return string(why)
}

// HostilesNear counts the hostile monsters within dist subtiles of the hero (the bot's journal of pre-emptions asks it).
func (f *Fighter) HostilesNear(snap *d2.Snapshot, dist int) int {
	n := 0
	for _, h := range Hostiles(snap, f.hostileCtx(snap.Player)) {
		if h.Dist <= float64(dist) {
			n++
		}
	}
	return n
}

func sortedKeys(m map[string]time.Duration) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func shortDetail(s string) string {
	if len(s) > 80 {
		return s[:80]
	}
	return s
}

// safetyFamily is the family a survival action pre-empts the attack loop as.
func safetyFamily(a SafetyAction) string {
	switch a {
	case TownPortal, CrowdAbandon:
		return journal.FamTown
	case DrinkLife, DrinkMana, DrinkRejuv:
		return journal.FamPotion
	}
	return journal.FamSurvive
}
