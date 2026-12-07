package d2dctl

import (
	"context"
	"fmt"
	"strings"
)

// The item service verbs of the private fork (apps/d2d/devctl/item_service_verbs.hpp, branch didle/item-verbs; owner design
// docs/design/imbue-socket-ui-2026-12-07.md): the one-time item rewards without the NPC dialog. item imbue|socket|personalize
// <unit id> puts the pack item on the cursor (0x19) and asks the NPC of that service on the level (0x38) when the game's own
// checks pass on a copy; item reward-state reads the three rewards' pending and granted quest bits. Ordinary input, no lab
// flag; caps lists input.item-service. Reply: one JSON line then "ok"; a refusal is "err <result> <why>" and nothing was sent.
// No game memory is written by the verb or by this client. Not verified live (the lab engine has no such verbs yet).

// CapInputItemService is the capability name a fork build with the item service verbs lists in "caps".
const CapInputItemService = "input.item-service"

// The item services, as the verb words and the reward-state "service" values.
const (
	ServiceImbue       = "imbue"       // Charsi, Tools of the Trade
	ServiceSocket      = "socket"      // Larzuk, Siege on Harrogath
	ServicePersonalize = "personalize" // Anya, Betrayal of Harrogath
)

// Item service results: "spent" in the reply, the others as refusal codes (VerbRefusal.Code). VerbErrItemCursorBusy is the one
// extra the design list does not name: the hand already holds an item.
const (
	ItemSpent             = "spent"
	ItemNoSuchItem        = "no_such_item"       // the unit id is not in the backpack
	ItemNotInRange        = "not_in_range"       // the NPC is more than 50 cells away in x or y, or not on this level
	ItemNotEligible       = "not_eligible"       // the game's item rule for the service says no
	ItemRewardUnavailable = "reward_unavailable" // the quest's pending bit is clear: not owed, or already spent
	ItemCursorBusy        = "cursor_busy"        // the hand holds an item
)

// ItemServiceResult is the reply of a spent item service.
type ItemServiceResult struct {
	Verb   string  `json:"verb"`
	Result string  `json:"result"`
	NPC    int     `json:"npc"`
	HcIdx  int     `json:"hc_idx"`
	Item   int     `json:"item"`
	Code   string  `json:"code"`
	Dist   float64 `json:"dist"`
}

// RewardState is one service's quest bits: Pending (bit 1) the reward owed and unspent, Granted (bit 0) one already spent.
type RewardState struct {
	Service string `json:"service"`
	Quest   int    `json:"quest"`
	Pending bool   `json:"pending"`
	Granted bool   `json:"granted"`
}

// ItemRewardState is the reply of item reward-state.
type ItemRewardState struct {
	Rewards []RewardState `json:"rewards"`
}

// Of returns the state of one service (the zero value, Service "", when the reply did not list it).
func (s ItemRewardState) Of(service string) RewardState {
	for _, r := range s.Rewards {
		if r.Service == service {
			return r
		}
	}
	return RewardState{}
}

// ItemService spends the one-time reward of service (ServiceImbue, ServiceSocket or ServicePersonalize) on pack item item.
// A refusal is a *VerbRefusal whose Code is one of the Item* results; an older build or a joined game is a plain error.
func (c *Client) ItemService(ctx context.Context, service string, item uint32) (ItemServiceResult, error) {
	var r ItemServiceResult
	switch service {
	case ServiceImbue, ServiceSocket, ServicePersonalize:
	default:
		return r, fmt.Errorf("d2dctl: unknown item service %q", service)
	}
	return r, c.worldDo(ctx, "item "+service, fmt.Sprintf("item %s %d", service, item), &r)
}

// ItemRewardState reads the pending and granted bits of the three rewards. It sends nothing to the game.
func (c *Client) ItemRewardState(ctx context.Context) (ItemRewardState, error) {
	var r ItemRewardState
	return r, c.worldDo(ctx, "item reward-state", "item reward-state", &r)
}

// IsItemServiceRefusal reports whether err is an item service refusal with one of the codes (any of the Item* codes when
// none is given: an older build answers an unknown "item imbue" with its lab-verbs error, which is not one).
func IsItemServiceRefusal(err error, codes ...string) bool {
	r, ok := IsVerbRefusal(err)
	if !ok || !strings.HasPrefix(r.Verb, "item ") {
		return false
	}
	if len(codes) == 0 {
		codes = []string{ItemNoSuchItem, ItemNotInRange, ItemNotEligible, ItemRewardUnavailable, ItemCursorBusy}
	}
	for _, c := range codes {
		if r.Code == c {
			return true
		}
	}
	return false
}
