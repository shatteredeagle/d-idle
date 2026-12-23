package bot

import (
	"sort"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/journal"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

// The decision journal, board part and the watchdog's facts (docs/journal.md, card whymvp1). Log only: it reads the board and
// writes lines, it never changes what the hero does.

const (
	journalRunsEvery  = 5 * time.Second  // how often the run statuses are compared
	journalReadyEvery = 30 * time.Second // how often the ready list of the watchdog is recomputed
	journalKillMax    = 16
	// journalStall is how long a run stays "running" with no status change and no kill before `journal ev=stall` is written
	// once (docs/journal.md). U: 20 game minutes is a guess from the chunk lengths of the earned runs, not measured.
	journalStall = 20 * time.Minute
)

type journalRT struct {
	mu        sync.Mutex
	runsAt    time.Time
	runs      map[string]questboard.Run // chunk key -> the live run at the last comparison; nil before the first
	readyAt   time.Time
	ready     []string
	since     map[string]time.Time // chunk key -> when its status last changed (stall watch)
	eng       *journal.Limiter     // engagePreempt: one line per family per EngageGap
	stalled   map[string]bool      // chunk key -> ev=stall already written for this status
	killAt    time.Time            // the last kill of any monster seen by observe: the run's only progress signal
	bossKills []string             // boss names that died since the last tick (observe), resolved by invTick
}

// setBossRun marks a board boss script running or over (bossRun) and tells the fighter, so a boss kill line says path=board
// while a script runs and path=leveler otherwise (docs/journal.md). A fighter without the setter is left alone.
func (r *Runner) setBossRun(on bool) {
	r.bossRun.Store(on)
	if !on {
		r.bossPortal.Store(false)
	}
	if f, ok := r.d.Fighter.(interface{ SetBoard(bool) }); ok {
		f.SetBoard(on)
	}
}

// noteBossKill queues a killed monster's name; invTick keeps the ones that are a board quest's boss. Own lock: observe holds obMu.
func (r *Runner) noteBossKill(name string) {
	j := &r.jr
	j.mu.Lock()
	j.killAt = r.e.Clock.Now()
	if len(j.bossKills) < journalKillMax {
		j.bossKills = append(j.bossKills, name)
	}
	j.mu.Unlock()
}

// boardJournal writes a `journal ev=run` line for every board run whose status or code changed since the last comparison
// (a run that left the live list reads `closed`). Compared every journalRunsEvery of bot clock, so it is no per-tick spam.
func (r *Runner) boardJournal() {
	rt := r.qbRT()
	if rt == nil || !r.questBoardOn() {
		return
	}
	now := r.e.Clock.Now()
	j := &r.jr
	j.mu.Lock()
	due := j.runsAt.IsZero() || now.Sub(j.runsAt) >= journalRunsEvery
	if due {
		j.runsAt = now
	}
	j.mu.Unlock()
	if !due {
		return
	}
	cur := rt.exec.SMRuns() // reads the plan file: never under a lock
	if cur == nil {
		return
	}
	j.mu.Lock()
	prev := j.runs
	j.runs = cur
	j.mu.Unlock()
	changes := runChanges(prev, cur)
	for _, c := range changes {
		r.e.Log.Info(journal.Msg, journal.KV(journal.EvRun, "quest", c.Quest, "chunk", c.Chunk, "from", c.From, "to", c.To, "code", c.Code, "vtMs", now.UnixMilli())...)
	}
	j.mu.Lock()
	st := stallWatch(j, cur, changes, now, journalStall)
	j.mu.Unlock()
	for _, s := range st {
		r.e.Log.Info(journal.Msg, journal.KV(journal.EvStall, "quest", s.Quest, "chunk", s.Chunk, "mins", int(s.Idle.Minutes()), "vtMs", now.UnixMilli())...)
	}
}

type stallRun struct {
	Quest, Chunk string
	Idle         time.Duration
}

// stallWatch lists the runs that are running and have shown no status change and no kill for at least limit, once per
// status. Caller holds j.mu. A kill anywhere counts as progress (killAt), so a long clear is not a stall.
func stallWatch(j *journalRT, cur map[string]questboard.Run, changes []runChange, now time.Time, limit time.Duration) []stallRun {
	if j.since == nil {
		j.since, j.stalled = map[string]time.Time{}, map[string]bool{}
	}
	for _, c := range changes {
		k := c.Quest + "/" + c.Chunk
		j.since[k] = now
		delete(j.stalled, k)
	}
	var out []stallRun
	for _, run := range cur {
		if run.Status != questboard.RunRunning {
			continue
		}
		k := run.Quest + "/" + run.Chunk
		last, ok := j.since[k]
		if !ok {
			j.since[k], last = now, now
		}
		if j.killAt.After(last) {
			last = j.killAt
			j.since[k] = last
			delete(j.stalled, k)
		}
		if idle := now.Sub(last); idle >= limit && !j.stalled[k] {
			j.stalled[k] = true
			out = append(out, stallRun{run.Quest, run.Chunk, idle})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Quest+out[a].Chunk < out[b].Quest+out[b].Chunk })
	return out
}

type runChange struct{ Quest, Chunk, From, To, Code string }

// runChanges lists the runs whose status or code differs between prev and cur, in chunk key order; a run that left the live
// list reads "closed" (finished or stopped), a new one reads from "". The first comparison (prev nil) lists every live run.
func runChanges(prev, cur map[string]questboard.Run) []runChange {
	var out []runChange
	keys := make([]string, 0, len(cur)+len(prev))
	for k := range cur {
		keys = append(keys, k)
	}
	for k := range prev {
		if _, ok := cur[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		old, was := prev[k]
		run, is := cur[k]
		switch {
		case is && (!was || old.Status != run.Status || old.Code != run.Code):
			out = append(out, runChange{run.Quest, run.Chunk, string(old.Status), string(run.Status), run.Code})
		case !is:
			out = append(out, runChange{old.Quest, old.Chunk, string(old.Status), "closed", ""})
		}
	}
	return out
}

// boardInvFacts fills the watchdog facts of f from the board: quests that read ready, and the boss kills that happened
// outside a live run of their quest. Called by invTick on the loop goroutine with no lock held.
func (r *Runner) boardInvFacts(f *invFacts) {
	rt := r.qbRT()
	j := &r.jr
	j.mu.Lock()
	kills := j.bossKills
	j.bossKills = nil
	j.mu.Unlock()
	if rt == nil || !r.questBoardOn() {
		return
	}
	if f.now.Sub(j.readyAt) >= journalReadyEvery || j.readyAt.IsZero() {
		ready := r.readyBossQuests(rt)
		j.mu.Lock()
		j.readyAt, j.ready = f.now, ready
		j.mu.Unlock()
	}
	j.mu.Lock()
	f.bossReady = append([]string(nil), j.ready...)
	runs := j.runs
	j.mu.Unlock()
	for _, name := range kills {
		for _, q := range rt.board.Quests() {
			if !bossOf(q, name) {
				continue
			}
			f.bossKills = append(f.bossKills, invBossKill{Quest: q.ID, Boss: name, InChunk: workingRun(runs, q.ID)})
		}
	}
}

// bossOf reports whether name is the boss of quest q (or of one of its chunks); names compare case-insensitively.
func bossOf(q questboard.Quest, name string) bool {
	if q.Boss != "" && strings.EqualFold(q.Boss, name) {
		return true
	}
	for _, c := range q.Chunks {
		if c.Boss != "" && strings.EqualFold(c.Boss, name) {
			return true
		}
	}
	return false
}

// workingRun reports a live run of quest that is being worked (not queued behind another, not parked).
func workingRun(runs map[string]questboard.Run, quest string) bool {
	for _, run := range runs {
		if run.Quest == quest && run.Status != questboard.RunQueued && run.Status != questboard.RunParked {
			return true
		}
	}
	return false
}

// readyBossQuests lists the quests the board starts by itself (autoStart ready) that read ready by the legacy word (safe),
// are in an act the hero has reached and are not done: for these a gate evaluation is expected within the watchdog window.
func (r *Runner) readyBossQuests(rt *boardRT) []string {
	rt.mu.Lock()
	class, w := rt.class, rt.w
	rt.mu.Unlock()
	if w.Level == 0 && w.Quests == nil {
		return nil // no snapshot yet
	}
	words, err := rt.board.LegacyReadiness(class, w.Level)
	if err != nil {
		return nil
	}
	var out []string
	for _, q := range rt.board.Quests() {
		if q.AutoStart != "ready" || q.Act > w.Act || w.Quest(taskID(q)).Stage >= task.StageDone {
			continue
		}
		for _, c := range q.Chunks {
			if words[questboard.ChunkKey(q.ID, c.ID)] == questboard.ReadySafe {
				out = append(out, q.ID)
				break
			}
		}
	}
	return out
}

// engageNear is how close a hostile must be for a non-fight decision to count as a pre-emption of the attack loop.
const engageNear = 20

// engagePreempt writes `journal ev=engage code=preempted_by` when the hero starts an activity other than fighting while
// a hostile monster is near (docs/journal.md, card fighttrace). The fight loop itself writes its own pre-emptions
// (survival, upkeep, resource policy); this is the part outside it: the goal chain doing something else with hostiles
// around. Log only, rate limited per family.
func (r *Runner) engagePreempt(snap *d2.Snapshot, code, chain string, now time.Time) {
	if snap == nil || snap.Player == nil || snap.Player.InTown() || code == WhyFight {
		return
	}
	hc, ok := r.d.Fighter.(interface {
		HostilesNear(*d2.Snapshot, int) int
	})
	if !ok {
		return
	}
	fam := engageFamily(code, chain)
	n := hc.HostilesNear(snap, engageNear)
	if n == 0 {
		return
	}
	j := &r.jr
	j.mu.Lock()
	if j.eng == nil {
		j.eng = journal.NewLimiter(journal.EngageGap, 0)
	}
	ok = j.eng.Allow(now, fam)
	j.mu.Unlock()
	if !ok {
		return
	}
	p := snap.Player
	r.e.Log.Info(journal.Msg, journal.KV(journal.EvEngage, "code", journal.CodePreemptedBy, "family", fam, "by", code, "hostiles", n,
		"hp", 100*p.Life/max(p.MaxLife, 1), "vtMs", now.UnixMilli())...)
}

// engageFamily maps a decision to the pre-emption family of the closed set.
func engageFamily(code, chain string) string {
	if code == WhyWalk {
		return journal.FamWalk
	}
	switch chain {
	case "chores", "claim", "player", "survive":
		return chain
	case "quest", "goldfarm", "recovery", "level":
		return journal.FamGoalHook
	}
	return journal.FamGoalHook
}
