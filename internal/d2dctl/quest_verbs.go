package d2dctl

import (
	"context"
	"fmt"
	"strings"
)

// The quest verbs of the private fork (apps/d2d/devctl/quest_verbs.hpp, branch didle/quest-verbs; design
// docs/design/quest-verbs-and-ui-text-2026-12-07.md): an NPC's quest talk without the pointer. quest talk sends 0x13
// Interact, quest hear 0x31 for a Talk topic the World offered, quest close shuts the talk as Escape does, quest service
// sends 0x19 then 0x38 (Charsi, Larzuk, Anya), quest status and quest text read. Ordinary input, no lab flag; caps lists
// input.quest-talk. Reply: one JSON line then "ok"; a refusal is "err <code> <why>" and nothing was sent (V read of the
// fork source and its test tests/quest_verbs_d2d.py; U on a lab instance until the lab image carries the branch).

// CapInputQuestTalk is the capability name a fork build with the quest verbs lists in "caps".
const CapInputQuestTalk = "input.quest-talk"

// Quest verb refusal codes the fork names (besides VerbErrClosed, VerbErrItem, VerbErrCursor and VerbErrRefused).
const (
	VerbErrNPC     = "npc"     // quest talk: no such NPC index on this level
	VerbErrNoMenu  = "nomenu"  // quest talk: that NPC has no menu to talk with
	VerbErrBusy    = "busy"    // quest talk: a talk with another NPC is open
	VerbErrPanel   = "panel"   // quest hear / close: an item panel or a store is open
	VerbErrLine    = "line"    // quest hear: the NPC does not offer that string now
	VerbErrGreet   = "greet"   // quest hear: a greeting, heard as the talk opened
	VerbErrService = "service" // quest service: the open menu offers no item service now
	VerbErrID      = "id"      // quest text: string ids are 0..65535
)

// QuestTalkResult is the reply of quest talk: the NPC index, its monstats class (hc_idx), its name and its distance.
type QuestTalkResult struct {
	NPC   int     `json:"npc"`
	HcIdx int     `json:"hc_idx"`
	Name  string  `json:"name"`
	Dist  float64 `json:"dist"`
}

// QuestLine is one quest message the World sent for the open talk: the speech's string id, whether it is a greeting
// (heard as the talk opened) and the string id of its Talk line's title.
type QuestLine struct {
	String int  `json:"string"`
	Greet  bool `json:"greet"`
	Title  int  `json:"title"`
}

// QuestStatus is the reply of quest status. Talk is the NPC index of the open talk (-1: none); Phase is none, speech,
// menu, panel or store; Speech the string id of the speech box shown (-1: none); Service whether the open menu offers
// the NPC's item service.
type QuestStatus struct {
	Talk    int         `json:"talk"`
	HcIdx   int         `json:"hc_idx"`
	Phase   string      `json:"phase"`
	Speech  int         `json:"speech"`
	Service bool        `json:"service"`
	Lines   []QuestLine `json:"lines"`
}

// Topics are the lines that are not greetings (the Talk submenu's quest topics).
func (s QuestStatus) Topics() []QuestLine {
	var out []QuestLine
	for _, l := range s.Lines {
		if !l.Greet {
			out = append(out, l)
		}
	}
	return out
}

// Greeted reports whether a greeting was among the lines (it was heard as the talk opened).
func (s QuestStatus) Greeted() bool {
	for _, l := range s.Lines {
		if l.Greet {
			return true
		}
	}
	return false
}

// QuestHearResult is the reply of quest hear.
type QuestHearResult struct {
	NPC    int `json:"npc"`
	String int `json:"string"`
	Title  int `json:"title"`
}

// QuestServiceResult is the reply of quest service: the item the NPC was asked to serve and its code.
type QuestServiceResult struct {
	NPC   int    `json:"npc"`
	HcIdx int    `json:"hc_idx"`
	Item  int    `json:"item"`
	Code  string `json:"code"`
}

// QuestTalk walks up to NPC npc (its "npcs" index) and opens its talk, as a click on it does. The World answers on
// arrival: poll QuestStatus for the talk to open. It primes the walk like CmdInteract does.
func (c *Client) QuestTalk(ctx context.Context, npc int) (QuestTalkResult, error) {
	if err := c.autoKick(ctx); err != nil {
		return QuestTalkResult{}, err
	}
	var r QuestTalkResult
	return r, c.worldDo(ctx, "quest talk", fmt.Sprintf("quest talk %d", npc), &r)
}

// QuestStatus reads the open talk and the quest lines the World sent for it.
func (c *Client) QuestStatus(ctx context.Context) (QuestStatus, error) {
	r := QuestStatus{Talk: -1, HcIdx: -1, Speech: -1}
	return r, c.worldDo(ctx, "quest status", "quest status", &r)
}

// QuestHear hears Talk topic str of the open talk (C->S 0x31, what choosing the line sends); the talk then closes.
func (c *Client) QuestHear(ctx context.Context, str int) (QuestHearResult, error) {
	var r QuestHearResult
	return r, c.worldDo(ctx, "quest hear", fmt.Sprintf("quest hear %d", str), &r)
}

// QuestClose shuts the talk as Escape does; the next frame tells the World and its talk-closed hooks run. It answers
// the NPC index that was open (-1: none).
func (c *Client) QuestClose(ctx context.Context) (int, error) {
	r := struct {
		NPC int `json:"npc"`
	}{NPC: -1}
	return r.NPC, c.worldDo(ctx, "quest close", "quest close", &r)
}

// QuestService asks the open menu's item service (Charsi's imbue, Larzuk's sockets, Anya's name) on pack item item.
func (c *Client) QuestService(ctx context.Context, item uint32) (QuestServiceResult, error) {
	var r QuestServiceResult
	return r, c.worldDo(ctx, "quest service", fmt.Sprintf("quest service %d", item), &r)
}

// QuestText reads string-table entries by id from the player's own game files ("" for an id the tables do not hold).
// The text is game text: it stays on the player's machine (never in the repo, a fixture, a committed log or telemetry).
func (c *Client) QuestText(ctx context.Context, ids ...int) (map[int]string, error) {
	if len(ids) == 0 {
		return map[int]string{}, nil
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	var r struct {
		Strings []struct {
			ID   int    `json:"id"`
			Text string `json:"text"`
		} `json:"strings"`
	}
	if err := c.worldDo(ctx, "quest text", "quest text "+strings.Join(parts, " "), &r); err != nil {
		return nil, err
	}
	out := make(map[int]string, len(r.Strings))
	for _, s := range r.Strings {
		out[s.ID] = s.Text
	}
	return out, nil
}

// IsQuestRefusal reports whether err is a quest verb refusal with one of the codes (any code when none is given).
func IsQuestRefusal(err error, codes ...string) bool {
	r, ok := IsVerbRefusal(err)
	if !ok || !strings.HasPrefix(r.Verb, "quest ") {
		return false
	}
	if len(codes) == 0 {
		return true
	}
	for _, c := range codes {
		if r.Code == c {
			return true
		}
	}
	return false
}
