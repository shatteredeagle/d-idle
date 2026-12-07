package talk

import (
	"context"
	"errors"
	"fmt"

	"d2lod-bot/internal/input"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
)

// The board's ChoiceSource (docs/design/imbue-socket-ui-2026-12-07.md, card C2): the candidates the town reads, the spend
// through the fork's item service verbs (input.ItemServiceVerbs, cap input.item-service) and the reward state they read.
// Without the cap the spend rides the dialogue flow (town.Imbue / town.Socket, #2378); Anya's personalize has no dialogue
// flow (U live) and needs the verbs.

// ChoiceServices is the part of *town.Town the choice needs; a Services without it gives no ChoiceSource.
type ChoiceServices interface {
	ChoiceCandidates(service string) ([]town.ChoiceCand, error)
	PrepareChoice(ctx context.Context, service string, item uint32) (town.Pick, error)
	WalkToService(ctx context.Context, service string) error
}

var _ ChoiceServices = (*town.Town)(nil)

// ErrNoDialogue is the spend of a service that has no dialogue flow while the build has no item service verbs.
var ErrNoDialogue = errors.New("talk: this reward needs the item service verbs (cap input.item-service); the dialogue flow is not built")

// ChoiceSource returns the board's choice source over this adapter's town, or nil when the town cannot list candidates.
func (d Adapter) ChoiceSource() questboard.ChoiceSource {
	cs, ok := d.T.(ChoiceServices)
	if !ok || d.E == nil {
		return nil
	}
	return Choices{A: d, cs: cs}
}

// Choices implements questboard.ChoiceSource. Spend must run on the runner loop's goroutine (it walks and clicks): the bot
// wraps it (internal/bot/questchoice.go).
type Choices struct {
	A  Adapter
	cs ChoiceServices
}

var _ questboard.ChoiceSource = Choices{}

// verbName maps the board's service word to the verb's.
func verbName(service string) (string, bool) {
	switch service {
	case questboard.ServiceImbue:
		return input.ServiceImbue, true
	case questboard.ServiceSockets:
		return input.ServiceSocket, true
	case questboard.ServicePersonalize:
		return input.ServicePersonalize, true
	}
	return "", false
}

func (c Choices) verbs() (input.ItemServiceVerbs, bool) {
	if c.A.E == nil || c.A.E.In == nil || !c.A.E.Planner.HasCap(input.CapItemService) {
		return nil, false
	}
	return input.AsItemServiceVerbs(c.A.E.In)
}

// Candidates reads the pack afresh. Stale says the hero is not standing in a town.
func (c Choices) Candidates(service string) (questboard.CandidateList, error) {
	cands, err := c.cs.ChoiceCandidates(service)
	if err != nil {
		return questboard.CandidateList{}, err
	}
	now := c.A.E.Clock.Now()
	list := questboard.CandidateList{Items: make([]questboard.Candidate, 0, len(cands)), AsOf: now}
	hero := ""
	if s, err := c.A.E.Snapshot(); err != nil || s == nil || s.Player == nil || !s.Player.InTown() {
		list.Stale = true
	} else {
		hero = s.Player.Name
	}
	for _, k := range cands {
		list.Items = append(list.Items, toCandidate(service, k, hero))
	}
	return list, nil
}

func toCandidate(service string, k town.ChoiceCand, hero string) questboard.Candidate {
	where := "pack"
	if k.Worn {
		where = "worn"
	}
	out := questboard.Candidate{Item: k.Unit.ID, Name: k.Name, Slot: k.Slot, Where: where, Base: k.Base, Quality: k.Quality,
		Stats: k.Stats, Warns: k.Warns}
	switch service {
	case questboard.ServiceImbue:
		out.Adds.Text = "becomes a rare item with 4 to 6 random properties (the exact properties are not known beforehand)"
		out.Hint = &questboard.Hint{GearScoreDelta: k.Gain, Basis: "score gain over what you wear in this slot (rare average assumed)"}
	case questboard.ServiceSockets:
		out.Adds.Text = fmt.Sprintf("gets %d sockets", k.Sockets)
		out.Adds.Sockets = k.Sockets
		out.Adds.RunewordBase = k.Runeword != ""
		out.Hint = &questboard.Hint{Basis: "sockets are not scored; the runeword note says what the base fits"}
	case questboard.ServicePersonalize:
		who := hero
		if who == "" {
			who = "your hero"
		}
		out.Adds.Text = "your hero's name is written on the item; it changes no property"
		out.Adds.NewName = who + "'s " + k.Name
	}
	return out
}

// Reward reads the game's reward bits through the verbs; ErrRewardUnknown without them.
func (c Choices) Reward(service string) (questboard.RewardState, error) {
	v, ok := c.verbs()
	name, known := verbName(service)
	if !ok || !known {
		return questboard.RewardState{}, questboard.ErrRewardUnknown
	}
	states, err := v.RewardStates()
	if err != nil {
		return questboard.RewardState{}, err
	}
	for _, s := range states {
		if s.Service == name {
			return questboard.RewardState{Pending: s.Pending, Granted: s.Granted}, nil
		}
	}
	return questboard.RewardState{}, questboard.ErrRewardUnknown
}

// Spend applies the reward to the item. Rule refusals of the game come back as questboard.SpendError (the board retries a
// not_in_range or cursor_busy, gives the choice back on no_such_item and not_eligible); a transport failure or an older
// build falls back to the dialogue flow.
func (c Choices) Spend(ctx context.Context, service string, item uint32) error {
	if v, ok := c.verbs(); ok {
		err := c.spendByVerb(ctx, v, service, item)
		if !errors.Is(err, errVerbFallback) {
			return err
		}
		c.A.E.Log.Warn("item service: verb failed, using the dialogue flow", "service", service, "item", item, "err", err)
	}
	return c.spendByDialogue(ctx, service, item)
}

// errVerbFallback marks a verb failure that is not a game rule (an older build, a joined game, the transport).
var errVerbFallback = errors.New("item service verb unavailable")

func (c Choices) spendByVerb(ctx context.Context, v input.ItemServiceVerbs, service string, item uint32) error {
	name, ok := verbName(service)
	if !ok {
		return fmt.Errorf("talk: unknown item service %q", service)
	}
	if _, err := c.cs.PrepareChoice(ctx, service, item); err != nil {
		if errors.Is(err, town.ErrNoTarget) {
			return questboard.SpendError{Code: input.ItemNoSuchItem}
		}
		return err
	}
	walked := false
	for {
		err := v.SpendReward(name, item)
		switch code := input.ItemOutcome(err); {
		case code == input.ItemSpent:
			return nil
		case code == input.ItemNotInRange && !walked:
			// The game checks the range: stand next to the NPC and ask once more; a second miss is the board's retry.
			walked = true
			if werr := c.cs.WalkToService(ctx, service); werr != nil {
				c.A.E.Log.Warn("item service: the walk to the NPC failed", "service", service, "err", werr)
				return questboard.SpendError{Code: input.ItemNotInRange}
			}
		case code != "":
			return questboard.SpendError{Code: code}
		default:
			return fmt.Errorf("%w: %v", errVerbFallback, err)
		}
	}
}

func (c Choices) spendByDialogue(ctx context.Context, service string, item uint32) error {
	var npc string
	switch service {
	case questboard.ServiceImbue:
		npc = task.NPCCharsi
	case questboard.ServiceSockets:
		npc = task.NPCLarzuk
	default:
		return ErrNoDialogue
	}
	err := c.A.Talk(ctx, npc, fmt.Sprintf("%s:%d", service, item))
	switch {
	case errors.Is(err, town.ErrNoTarget):
		return questboard.SpendError{Code: input.ItemNoSuchItem}
	case errors.Is(err, town.ErrNotInTown):
		return questboard.SpendError{Code: input.ItemNotInRange}
	}
	return err
}
