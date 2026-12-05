package bot

import (
	"strings"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
)

// The leveler's boss dungeon guard (card bosslog, owner decision 2026-12-04, docs/research/boss-kill-quality-and-leveler-2026-12-04.md
// section 1): while a boss's act gate is unmet and the boss is alive, the level picker keeps out of the level it stands on, so
// the leveler's plain clear cannot kill a boss below the gate the board enforces. Data, not Go: a plan row names the boss
// (`boss_guard` in progression-normal.json, Step.BossGuard) and the area comes from the boss's encounter row
// (internal/boss/encounters.json, stage.area). Taking the field off the row switches the guard off; there is no knob.

// bossGuardAreas lists the areas the guarded steps keep the picker out of: the stage area of each step's boss for which held
// reports the guard closed. area gives a boss's level (0: unknown, the row adds nothing).
func bossGuardAreas(steps []Step, area func(boss string) int, held func(boss string) bool) []int {
	var out []int
	seen := map[int]bool{}
	for _, s := range steps {
		if s.BossGuard == "" {
			continue
		}
		if a := area(s.BossGuard); a != 0 && !seen[a] && held(s.BossGuard) {
			seen[a] = true
			out = append(out, a)
		}
	}
	return out
}

// bossGuardExclude adds the guarded boss levels to ex and returns the guard's reason words ("" when none was added). The
// board must be on: without it there is no act gate to honour and nothing is held.
func (r *Runner) bossGuardExclude(ex map[int]bool, s *d2.Snapshot) string {
	if r.d.Plan == nil || s == nil || s.Player == nil || !r.questBoardOn() {
		return ""
	}
	enc, err := boss.Encounters()
	if err != nil {
		return ""
	}
	var names []string
	for _, a := range bossGuardAreas(r.d.Plan.Steps[difficultyName(s.Player.Difficulty)], func(b string) int { return enc[b].Stage.Area }, r.bossGateHeld) {
		ex[a] = true
		names = append(names, r.areaName(a))
	}
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, ",")
}

// bossGateHeld reports that the board's act gate for name is unmet right now and the boss is not dead yet.
func (r *Runner) bossGateHeld(name string) bool {
	rt := r.qbRT()
	if rt == nil {
		return false
	}
	var quest string
	for _, q := range rt.board.Quests() {
		if bossOf(q, name) {
			quest = q.ID
			break
		}
	}
	if quest == "" {
		return false
	}
	rt.mu.Lock()
	unmet := rt.gateSeen[quest] != "" // the key of the unmet items; "" or absent = met or not yet read
	rt.mu.Unlock()
	return unmet && !(taskActs{r: r}).bossDead(name)
}
