package legit

// The constants of data/legit/facts.json (card legitfacts); TestFactsMatchJSON keeps the two equal. V = read in the
// d2d fork source and summarised in our own words (owner 2026-11-28: enough for V); S and U facts never make a rule
// emit Impossible.

// QuestFact is one quest reward, earned once per difficulty (V: one quest block per difficulty in the save, the fork
// pays from the active difficulty's block).
type QuestFact struct {
	ID          string
	Word        int // quest word index in a difficulty's quest block (internal/saves questTable)
	Act         int
	SkillPoints int
	StatPoints  int
	Life        int
	Book        bool   // the point arrives only when the Book of Skill is read
	Status      string // V, S or U
	// BitU: the reward-paid bit of the quest word is U. Den of Evil: bit 0 stays clear after the payout on d2d (Phase 1
	// finding), so a non-zero word is the only proof of the quest and bit 0 never says the reward was not paid.
	BitU bool
}

var questFacts = []QuestFact{
	{ID: "den_of_evil", Word: 1, Act: 1, SkillPoints: 1, Status: "V", BitU: true},
	{ID: "radament", Word: 9, Act: 2, SkillPoints: 1, Book: true, Status: "V"},
	{ID: "lam_esen", Word: 17, Act: 3, StatPoints: 5, Status: "V"},
	{ID: "golden_bird", Word: 20, Act: 3, Life: 20, Status: "V"},
	{ID: "izual", Word: 25, Act: 4, SkillPoints: 2, Status: "V"},
	{ID: "scroll_of_resistance", Word: 37, Act: 5, Status: "S"},
}

// QuestFacts returns a copy of the quest reward table.
func QuestFacts() []QuestFact { return append([]QuestFact(nil), questFacts...) }

func questFact(id string) (QuestFact, bool) {
	for _, q := range questFacts {
		if q.ID == id {
			return q, true
		}
	}
	return QuestFact{}, false
}

const (
	PursePerLevel = 10000   // V fork: gold pickup fills the purse up to level x 10000
	StashCap      = 2500000 // V fork: a stash deposit stops at 2,500,000, flat
	SkillPerLevel = 1       // V fork: each level gained adds one skill point (stat points: charstats StatPerLevel)
	riteWord      = 39      // Rite of Passage quest word (internal/saves questTable)
	eveWord       = 40      // Eve of Destruction
)

// RiteLevel is the level the Ancients accept, by difficulty (V fork: (difficulty index + 1) x 20).
var RiteLevel = [3]int{20, 40, 60}

// actBoss are the quest words whose being touched opens the next act: the act's last quest and its "act complete"
// word (S: game knowledge; which bit means done is U, so only a non-zero word is read).
var actBoss = [4][2]int{{6, 7}, {14, 15}, {22, 23}, {27, 28}}

// waypointAct is the act of waypoint bit i (S: the bit order of internal/saves waypointTable).
func waypointAct(bit int) int {
	switch {
	case bit < 9:
		return 1
	case bit < 18:
		return 2
	case bit < 27:
		return 3
	case bit < 30:
		return 4
	default:
		return 5
	}
}
