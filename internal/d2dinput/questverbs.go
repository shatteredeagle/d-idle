package d2dinput

import (
	"fmt"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/input"
)

// The fork's quest verbs (d2dctl/quest_verbs.go) as input.QuestVerbs. Nothing here decides whether to use them: the
// talk layer asks the planner for input.quest-talk and the knob quests.talkVerb, and keeps the click dialogue as the
// fallback.

// TalkTo opens the talk with the NPC whose snapshot unit id is npc (d2dsrc lists NPCs as NPCIDBase + "npcs" index).
func (c *Controller) TalkTo(npc uint32) (int, error) {
	if npc < d2dsrc.NPCIDBase || npc >= d2dsrc.PortalIDBase || npc == d2dsrc.MercID {
		return -1, fmt.Errorf("d2dinput: unit %#x is not an NPC of the npcs list", npc)
	}
	if err := c.prime(); err != nil {
		return -1, err
	}
	r, err := c.C.QuestTalk(c.ctx(), int(npc-d2dsrc.NPCIDBase))
	if err != nil {
		return -1, err
	}
	return r.NPC, nil
}

// TalkState reads the open talk.
func (c *Controller) TalkState() (input.QuestTalk, error) {
	s, err := c.C.QuestStatus(c.ctx())
	if err != nil {
		return input.QuestTalk{Talk: -1}, err
	}
	return questTalk(s), nil
}

func questTalk(s d2dctl.QuestStatus) input.QuestTalk {
	q := input.QuestTalk{Talk: s.Talk, Phase: s.Phase, Service: s.Service}
	for _, l := range s.Lines {
		q.Lines = append(q.Lines, input.QuestLine{String: l.String, Greet: l.Greet, Title: l.Title})
	}
	return q
}

// Hear hears Talk topic str of the open talk.
func (c *Controller) Hear(str int) error {
	_, err := c.C.QuestHear(c.ctx(), str)
	return err
}

// EndTalk shuts the talk as Escape does.
func (c *Controller) EndTalk() error {
	_, err := c.C.QuestClose(c.ctx())
	return err
}

// Serve asks the open menu's item service on pack item item.
func (c *Controller) Serve(item uint32) error {
	_, err := c.C.QuestService(c.ctx(), item)
	return err
}

// Texts reads string-table entries from the player's own game files.
func (c *Controller) Texts(ids ...int) (map[int]string, error) { return c.C.QuestText(c.ctx(), ids...) }

var _ input.QuestVerbs = (*Controller)(nil)
