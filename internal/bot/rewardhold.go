package bot

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Quest rewards the player claims (owner decision 2026-11-28, live1 L4): the game pays a quest reward on the first
// contact with the reward NPC, and any chore that passes him counts (the act 1 potion seller is Akara). A quest whose
// reward step is a talk row with `claim: "player"` (data/questspec) is therefore never reached by the bot while its
// reward waits: the town skips every vendor visit to that NPC, the legacy claim list and the step executor refuse, and
// `ops status --why` carries a line that says so. A row with no claim (or "bot") is claimed by the bot as before.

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

// townRewardHolder is what the town adds to Townsman for the hold (an optional interface: a fake Town may not have it).
type townRewardHolder interface {
	SetRewardHold(held map[int]string, note func(what, need string))
}

// healHeld says the healer of this town is the NPC whose reward waits for the player: a heal trip cannot succeed there,
// so the below-the-resume-line trip is not started (it ran every tick and starved the player's hand-in tap, V: Proving
// Ground resume, 2026-12-03). The hero heals by regeneration and potions meanwhile.
func (r *Runner) healHeld(area int) bool {
	h, ok := r.d.Town.(interface{ HealHeld(int) bool })
	return ok && h.HealHeld(area)
}

// syncRewardHold hands the held NPCs to the town once per tick, and clears them when nothing waits.
func (r *Runner) syncRewardHold(s *d2.Snapshot) {
	th, ok := r.d.Town.(townRewardHolder)
	if !ok {
		return
	}
	held := map[int]string{}
	for class, qs := range r.rewardHeld(s) {
		held[class] = strings.Join(qs, ", ")
	}
	th.SetRewardHold(held, r.noteStanding)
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
