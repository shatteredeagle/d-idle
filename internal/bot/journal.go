package bot

import (
	"strings"
	"sync"
	"time"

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
)

type journalRT struct {
	mu        sync.Mutex
	runsAt    time.Time
	runs      map[string]questboard.Run // chunk key -> the live run at the last comparison; nil before the first
	readyAt   time.Time
	ready     []string
	bossKills []string // boss names that died since the last tick (observe), resolved by invTick
}

// noteBossKill queues a killed monster's name; invTick keeps the ones that are a board quest's boss. Own lock: observe holds obMu.
func (r *Runner) noteBossKill(name string) {
	j := &r.jr
	j.mu.Lock()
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
	if prev == nil {
		prev = map[string]questboard.Run{}
	}
	emit := func(k string, from, to questboard.Run, closed bool) {
		ref := to
		if closed {
			ref = from
		}
		toS, code := string(to.Status), to.Code
		if closed {
			toS, code = "closed", ""
		}
		r.e.Log.Info(journal.Msg, journal.KV(journal.EvRun, "quest", ref.Quest, "chunk", ref.Chunk, "from", string(from.Status), "to", toS, "code", code, "vtMs", now.UnixMilli())...)
	}
	for k, run := range cur {
		if old, ok := prev[k]; !ok || old.Status != run.Status || old.Code != run.Code {
			emit(k, old, run, false)
		}
	}
	for k, old := range prev {
		if _, ok := cur[k]; !ok {
			emit(k, old, questboard.Run{}, true)
		}
	}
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
