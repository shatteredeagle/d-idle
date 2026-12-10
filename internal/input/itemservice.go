package input

import "fmt"

// CapItemService is the capability of a fork build with the item service verbs (item imbue, socket, personalize,
// reward-state: docs/design/imbue-socket-ui-2026-12-07.md section 10): the one-time item rewards (Charsi's imbue, Larzuk's
// sockets, Anya's name) spent as the client's own messages without the NPC dialog, and the rewards' quest bits read.
// Ordinary input; no game memory is written. A backend without the name has no such verb, and the dialogue flow stays.
const CapItemService = "input.item-service"

// The item services, as the verbs name them.
const (
	ServiceImbue       = "imbue"
	ServiceSocket      = "socket"
	ServicePersonalize = "personalize"
)

// The results of a spend. ItemSpent is a nil error; the others come back as a rule refusal whose RefusalCode is the result.
const (
	ItemSpent             = "spent"
	ItemNoSuchItem        = "no_such_item"
	ItemNotInRange        = "not_in_range"
	ItemNotEligible       = "not_eligible"
	ItemRewardUnavailable = "reward_unavailable"
	ItemCursorBusy        = "cursor_busy"
)

// RewardState is one service's quest bits: Pending is a reward owed and unspent, Granted one already spent.
type RewardState struct {
	Service string
	Pending bool
	Granted bool
}

// ItemServiceVerbs spends the one-time item rewards. A refusal of the game's rules (the Item* results) comes back as an
// error with RuleRefusal() and RefusalCode(); any other error (transport, an older build, a joined game) means the caller
// keeps the dialogue flow.
type ItemServiceVerbs interface {
	// SpendReward puts pack item item on the cursor and asks the NPC of service for it; the NPC must be in range.
	SpendReward(service string, item uint32) error
	// RewardStates reads the pending and granted bits of every service (read only).
	RewardStates() ([]RewardState, error)
}

// ItemOutcome names the result of a SpendReward error: ItemSpent for nil, the refusal code for a rule refusal, "" for any
// other error.
func ItemOutcome(err error) string {
	if err == nil {
		return ItemSpent
	}
	if IsRuleRefusal(err) {
		return RefusalCode(err)
	}
	return ""
}

// AsItemServiceVerbs returns c's item service verbs: c itself, or the world verbs a wrapper holds when they also serve.
func AsItemServiceVerbs(c Controller) (ItemServiceVerbs, bool) {
	if q, ok := c.(ItemServiceVerbs); ok {
		return q, true
	}
	if h, ok := c.(worldVerbsHolder); ok {
		if v, ok := h.WorldVerbs(); ok {
			if q, ok := v.(ItemServiceVerbs); ok {
				return q, true
			}
		}
	}
	return nil, false
}

// FakeItemService is an ItemServiceVerbs for tests: it records the calls and a Fail entry per service refuses the spend
// (Refusal(code) for a rule refusal, any other error for a fallback). A spend that passes spends the fake's reward: Pending
// goes false and Granted true, so a second spend answers reward_unavailable like the game does.
type FakeItemService struct {
	Calls  []string
	Fail   map[string]error
	States map[string]RewardState
}

// NewFakeItemService returns a fake with every reward pending.
func NewFakeItemService() *FakeItemService {
	return &FakeItemService{States: map[string]RewardState{
		ServiceImbue:       {Service: ServiceImbue, Pending: true},
		ServiceSocket:      {Service: ServiceSocket, Pending: true},
		ServicePersonalize: {Service: ServicePersonalize, Pending: true},
	}}
}

func (f *FakeItemService) SpendReward(service string, item uint32) error {
	f.Calls = append(f.Calls, fmt.Sprintf("%s %d", service, item))
	if err := f.Fail[service]; err != nil {
		return err
	}
	st, ok := f.States[service]
	if !ok {
		return fmt.Errorf("input: unknown item service %q", service)
	}
	if !st.Pending {
		return Refusal(ItemRewardUnavailable)
	}
	st.Pending, st.Granted = false, true
	f.States[service] = st
	return nil
}

func (f *FakeItemService) RewardStates() ([]RewardState, error) {
	var out []RewardState
	for _, s := range []string{ServiceImbue, ServiceSocket, ServicePersonalize} {
		if st, ok := f.States[s]; ok {
			out = append(out, st)
		}
	}
	return out, nil
}

var _ ItemServiceVerbs = (*FakeItemService)(nil)
