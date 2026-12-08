package bot

import (
	"context"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/splits"
	"d2lod-bot/internal/task"
)

// Saver writes the character file now without leaving the game (d2dctl.Client.Save). Optional (Deps.Saver).
type Saver interface {
	Save(ctx context.Context) error
}

// splitSaveTimeout bounds the save verb: d2d answers within a frame, so a longer wait means the channel is stuck and
// play must go on.
const splitSaveTimeout = 2 * time.Second

// logSplits writes a "split" line for each table quest that reads done for the first time (docs/splits.md). It changes
// no game behaviour; with bot.saveAtSplit and a Saver it also asks d2d to write the character file. v is the quest view
// just read; called from pollQuests with obMu held.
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
		Potions: int(r.drank.Load()), Gold: p.Gold + p.StashGold, Area: int(p.Area), Restarts: restartCount(o.newGames, o.plannedGames, o.recycles, o.lostRestarts)}
	fired := o.splits.Poll(diff, done, c, first)
	saved := false // one save covers every split of this poll
	tried := false
	for _, s := range fired {
		if !s.Pre {
			if !tried {
				saved, tried = r.saveAtSplit(s.ID), true
			}
			s.Saved = saved
		}
		r.e.Log.Info("split", s.KV()...)
	}
}

// saveAtSplit asks d2d to write the character file and reports whether it did. Every skip and failure is a log line,
// never an error for the caller (docs/research/fork-save-verb-2026-12-03.md).
func (r *Runner) saveAtSplit(id string) bool {
	if r.e.Tune.Bot.SaveAtSplit <= 0 {
		return false
	}
	if r.d.Saver == nil {
		r.e.Log.Info("split save skipped: no d2d control channel", "id", id)
		return false
	}
	if err := r.saveVerb(); err != nil {
		r.e.Log.Warn("split save failed", "id", id, "err", err)
		return false
	}
	r.e.Log.Info("split save ok", "id", id)
	return true
}

// saveVerb calls the d2d save verb under splitSaveTimeout (shared by the split save and the in-place save point).
func (r *Runner) saveVerb() error {
	ctx, cancel := context.WithTimeout(context.Background(), splitSaveTimeout)
	defer cancel()
	return r.d.Saver.Save(ctx)
}
