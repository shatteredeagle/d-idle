package bot

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/splits"
	"d2lod-bot/internal/task"
)

// logSplits writes a "split" line for each table quest that reads done for the first time (docs/splits.md). Pure logging:
// it changes no behaviour. v is the quest view just read; called from pollQuests with obMu held.
func (r *Runner) logSplits(p *d2.Player, diff int, v QuestView) {
	o := &r.ob
	if o.splits == nil {
		t, err := splits.Default()
		if err != nil {
			r.e.Log.Warn("splits table unusable, splits off", "err", err)
			o.splits = splits.NewTracker(splits.Table{})
		} else {
			o.splits = splits.NewTracker(t)
		}
	}
	done := map[string]bool{}
	for id, q := range v.Quests {
		if q.Stage >= task.StageDone {
			done[id] = true
		}
	}
	first := !o.splitPolled[diff]
	if o.splitPolled == nil {
		o.splitPolled = map[int]bool{}
	}
	o.splitPolled[diff] = true
	c := splits.Counters{Clvl: p.Level, Kills: int(r.lifetimeKills(p.Name)), KillsGame: o.kills, Deaths: o.deaths,
		Potions: int(r.drank.Load()), Gold: p.Gold + p.StashGold, Restarts: restartCount(o.newGames, o.plannedGames, o.recycles, o.lostRestarts)}
	for _, s := range o.splits.Poll(diff, done, c, first) {
		r.e.Log.Info("split", s.KV()...)
	}
}
