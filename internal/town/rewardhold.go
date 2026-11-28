package town

import (
	"errors"
	"fmt"
	"sync"
)

// ErrRewardHold: the NPC holds a quest reward the player claims (owner decision 2026-11-28). The game pays a quest reward
// on the first contact with its NPC, a vendor visit included, so the bot does not go near him until the player has.
var ErrRewardHold = errors.New("town: npc holds a quest reward for the player")

type rewardHold struct {
	mu   sync.Mutex
	held map[int]string // NPC class -> the quests whose reward waits
	note func(what, need string)
}

// SetRewardHold sets the NPC classes the town stays away from (nil or empty: none). note gets the status line.
func (t *Town) SetRewardHold(held map[int]string, note func(what, need string)) {
	t.rh.mu.Lock()
	t.rh.held, t.rh.note = held, note
	t.rh.mu.Unlock()
}

// heldOut is nil when one of classes may be visited, else ErrRewardHold naming what is skipped. A vendor with a second
// class in the list (an act with two sellers) is still used through that class.
func (t *Town) heldOut(classes []int) error {
	t.rh.mu.Lock()
	held, note := t.rh.held, t.rh.note
	t.rh.mu.Unlock()
	if len(held) == 0 || len(classes) == 0 {
		return nil
	}
	var quests string
	for _, c := range classes {
		q, h := held[c]
		if !h {
			return nil
		}
		quests = q
	}
	why := fmt.Sprintf("the reward of %s waits for you; the shop of this NPC is skipped (potions come from the belt and stash, or another seller)", quests)
	t.e.Log.Info("town: npc skipped, a quest reward waits for the player", "classes", classes, "quests", quests)
	if note != nil {
		note("quest reward", why)
	}
	return fmt.Errorf("%w: %s", ErrRewardHold, quests)
}
