package d2dinput

import (
	"d2lod-bot/internal/input"
)

// The fork's item service verbs (d2dctl/item_service.go) as input.ItemServiceVerbs. Nothing here decides whether to use them:
// the caller asks the planner for input.item-service and keeps the dialogue flow as the fallback. A refusal comes back as the
// d2dctl VerbRefusal (a rule refusal whose code is one of the input.Item* results).

// SpendReward spends service's one-time reward on pack item item; the NPC must be within range.
func (c *Controller) SpendReward(service string, item uint32) error {
	_, err := c.C.ItemService(c.ctx(), service, item)
	return err
}

// RewardStates reads the pending and granted bits of the three rewards.
func (c *Controller) RewardStates() ([]input.RewardState, error) {
	s, err := c.C.ItemRewardState(c.ctx())
	if err != nil {
		return nil, err
	}
	out := make([]input.RewardState, 0, len(s.Rewards))
	for _, r := range s.Rewards {
		out = append(out, input.RewardState{Service: r.Service, Pending: r.Pending, Granted: r.Granted})
	}
	return out, nil
}

var _ input.ItemServiceVerbs = (*Controller)(nil)
