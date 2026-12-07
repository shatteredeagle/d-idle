package bot

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Quest rewards the player claims (owner decision 2026-11-28, live1 L4): the game pays a quest reward on the first
// contact with the reward NPC. A quest whose reward step is a talk row with `claim: "player"` (data/questspec) is never
// claimed by the bot while its reward waits: the legacy claim list and the step executor refuse the talk, and
// `ops status --why` carries a line that says so. A row with no claim (or "bot") is claimed by the bot as before.
// Owner decision 2026-12-07: the reward never blocks a service chore. The town heals, shops, repairs and stashes at
// that NPC as at any other; only the reward dialogue (the hand-in) stays the player's.

// rewardHeld lists the NPC classes whose reward is waiting for the player, with the quests, from the live quest reader.
func (r *Runner) rewardHeld(s *d2.Snapshot) map[int][]string {
	if r.playerHandIn.Load() {
		return nil // the player claims this reward himself (his tap): nothing is held from him
	}
	td := r.d.Task
	if td == nil || td.Quests == nil || !td.QuestsLive || s == nil || s.Player == nil {
		return nil
	}
	v, ok := td.Quests.Read(int(s.Player.Difficulty))
	if !ok {
		return nil
	}
	execStep("", "") // loads the embedded chains once
	out := map[int][]string{}
	for q, st := range v.Quests {
		if st.Stage != task.StageCleared {
			continue
		}
		if class, ok := execPlayerNPC[q]; ok {
			out[class] = append(out[class], q)
		}
	}
	for _, qs := range out {
		sort.Strings(qs)
	}
	return out
}

// rewardOfQuestHeld says the reward of this quest waits for the player (the quest reads cleared and its reward step is a
// player claim): no bot walk to the giver.
func (r *Runner) rewardOfQuestHeld(s *d2.Snapshot, quest string) bool {
	for _, qs := range r.rewardHeld(s) {
		for _, q := range qs {
			if q == quest {
				return true
			}
		}
	}
	return false
}

// rewardLeftToPlayer says whether the step executor must not talk to the NPC class: a cleared quest's reward there is
// the player's to claim.
func (r *Runner) rewardLeftToPlayer(class int) (string, bool) {
	qs := r.rewardHeld(r.latest())[class]
	if len(qs) == 0 {
		return "", false
	}
	return fmt.Sprintf("the reward of %s waits for you; the bot does not claim it", strings.Join(qs, ", ")), true
}
