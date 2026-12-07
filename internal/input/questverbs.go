package input

// CapQuestTalk is the capability of a fork build with the quest verbs (quest talk, status, hear, close, service, text:
// docs/design/quest-verbs-and-ui-text-2026-12-07.md): an NPC's quest talk as the client's own messages, no pointer.
// Ordinary input; the bot's talk layer uses them when the build lists the name and the knob quests.talkVerb is 1, with
// the click dialogue as the fallback.
const CapQuestTalk = "input.quest-talk"

// QuestLine is one quest message of the open talk: its speech string id, whether it is a greeting (heard as the talk
// opened) and the string id of the Talk line's title.
type QuestLine struct {
	String int
	Greet  bool
	Title  int
}

// QuestTalk is the state of the NPC talk: Talk is the NPC's backend index (-1: no talk open); Phase is none, speech,
// menu, panel or store; Service says the open menu offers the NPC's item service.
type QuestTalk struct {
	Talk    int
	Phase   string
	Service bool
	Lines   []QuestLine
}

// Open reports whether a talk is open.
func (q QuestTalk) Open() bool { return q.Talk >= 0 }

// Topics are the lines that are not greetings.
func (q QuestTalk) Topics() []QuestLine {
	var out []QuestLine
	for _, l := range q.Lines {
		if !l.Greet {
			out = append(out, l)
		}
	}
	return out
}

// QuestVerbs is the verb side of an NPC's quest talk. A refusal of the game's rules comes back as an error that
// implements RuleRefusal() bool and RefusalCode() string (input.IsRuleRefusal, input.RefusalCode); any other error
// (transport, an older build, a joined game) means the caller uses the click path.
type QuestVerbs interface {
	// TalkTo walks to the NPC with unit id npc (as the snapshot lists it) and opens its talk; it returns the NPC's
	// backend index (what QuestTalk.Talk reports once the talk is open).
	TalkTo(npc uint32) (int, error)
	// TalkState reads the open talk.
	TalkState() (QuestTalk, error)
	// Hear hears Talk topic str of the open talk; the talk closes after it.
	Hear(str int) error
	// EndTalk shuts the talk as Escape does (the World runs its talk-closed hooks the next frame).
	EndTalk() error
	// Serve asks the open menu's item service on pack item item.
	Serve(item uint32) error
	// Texts reads string-table entries from the player's own game files. The text never leaves the player's machine.
	Texts(ids ...int) (map[int]string, error)
}

// AsQuestVerbs returns c's quest verbs: c itself, or the world verbs a wrapper holds when they also talk.
func AsQuestVerbs(c Controller) (QuestVerbs, bool) {
	if q, ok := c.(QuestVerbs); ok {
		return q, true
	}
	if h, ok := c.(worldVerbsHolder); ok {
		if v, ok := h.WorldVerbs(); ok {
			if q, ok := v.(QuestVerbs); ok {
				return q, true
			}
		}
	}
	return nil, false
}
