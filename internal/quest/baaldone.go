package quest

import "fmt"

// BaalQuest is the quest id whose word means "Baal is dead in this difficulty" (saves quest table index 40,
// docs/progression/quests.md row Eve of Destruction).
//
// U: the game's real "difficulty finished" flag position is not read live. The best evidence is the Eve of
// Destruction word being Done (bit 0 or bit 15, Interpret), the same signal saves.Decode already uses for the
// next difficulty's Unlocked flag (internal/saves/progress.go) and quests.md names as the proxy. Nothing here was
// checked against a character that killed Baal; that is a live check (docs/diffready.md).
const BaalQuest = "eve_of_destruction"

// BaalState is one answer of BaalDead.
type BaalState struct {
	Dead     bool     // the Eve of Destruction word is Done
	Known    bool     // some source knew the word; when false Dead is false and means "unknown", not "alive"
	Evidence Evidence // how sure the answering source is (a proxy never counts as proof for a hop)
	Raw      uint16
}

// BaalDead reads whether Baal is dead in difficulty diff (0 normal, 1 nightmare, 2 hell). Hell has no next
// difficulty, but the question is still well formed. A difficulty outside 0..2 is an error naming it.
func BaalDead(r Reader, diff int) (BaalState, error) {
	if diff < 0 || diff > 2 {
		return BaalState{}, fmt.Errorf("quest: no difficulty %d (want 0 normal, 1 nightmare, 2 hell)", diff)
	}
	in := r.Quest(diff, BaalQuest)
	if in.Evidence == EvNone {
		return BaalState{}, nil
	}
	return BaalState{Dead: in.Status == Done, Known: true, Evidence: in.Evidence, Raw: in.Raw}, nil
}

// AndarielQuest is the quest id whose word means "Andariel is dead in this difficulty" (Sisters to the Slaughter).
const AndarielQuest = "sisters_to_the_slaughter"

// The kill words of the other act bosses (card killwords, ADR 0046 item 4): The Seven Tombs (quest word 14), The Guardian (22)
// and Terror's End (27) in docs/progression/quests.md. Like Andariel's, each is Done or reward-pending once the boss is dead
// (the kill sets the pending bit; Tyrael's talk sets bit 0 for Duriel, the red portal and Tyrael's portal object end the
// other two). U: none of the three was read against a character that killed the boss; the same live check as the Baal word.
const (
	DurielQuest   = "seven_tombs"
	MephistoQuest = "guardian"
	DiabloQuest   = "terrors_end"
)

// BossQuest names the quest word that says a feat boss is dead, "" for a boss with no word (the catalog validator uses it).
func BossQuest(boss string) string {
	switch boss {
	case "baal":
		return BaalQuest
	case "andariel":
		return AndarielQuest
	case "duriel":
		return DurielQuest
	case "mephisto":
		return MephistoQuest
	case "diablo":
		return DiabloQuest
	}
	return ""
}

// BossDead is BaalDead for any boss of BossQuest. Andariel counts as dead when her word is Done or its reward is pending
// (the kill sets the pending bit before Warriv's talk sets bit 0, as Radament's does, state.go Interpret). U: not read
// against a character that killed her (docs/automation-unlocks.md); the same live check as the Baal word.
func BossDead(r Reader, boss string, diff int) (BaalState, error) {
	q := BossQuest(boss)
	if q == "" {
		return BaalState{}, fmt.Errorf("quest: no kill word for boss %q", boss)
	}
	if boss == "baal" {
		return BaalDead(r, diff)
	}
	if diff < 0 || diff > 2 {
		return BaalState{}, fmt.Errorf("quest: no difficulty %d (want 0 normal, 1 nightmare, 2 hell)", diff)
	}
	in := r.Quest(diff, q)
	if in.Evidence == EvNone {
		return BaalState{}, nil
	}
	return BaalState{Dead: in.Status == Done || in.Pending, Known: true, Evidence: in.Evidence, Raw: in.Raw}, nil
}
