package task

import (
	"d2lod-bot/internal/d2"
)

// NightmareAll is the Nightmare campaign over every act that has nodes (nightmare_all), see nightmare.go.
func NightmareAll(cain bool) *Campaign { return difficultyAll("nightmare_all", d2.Nightmare, cain) }

// HellAll is the Hell campaign over every act that has nodes (hell_all). The Hell resist penalty (-100) and the
// immunity work are the fighter's business (docs/difficulty.md); this only orders the quests and gates them.
func HellAll(cain bool) *Campaign { return difficultyAll("hell_all", d2.Hell, cain) }

// NextDifficulty names the difficulty to start once the current one is finished: "nightmare" after Normal, "hell"
// after Nightmare, "" after Hell or while Baal is not dead. baalDone is the Eve of Destruction state read for the
// current difficulty (the Baal kill unlocks the next one, S docs/progression/difficulty.md section 3, G1). The bot
// switches by starting a new game with that difficulty (bot.ensureDifficulty -> Cycler.NewGame), driven by the goal's
// Params.Difficulty; the level gate is the runner's readiness (EntryLevel is the campaign floor).
func NextDifficulty(cur string, baalDone bool) string {
	if !baalDone {
		return ""
	}
	switch cur {
	case "", "normal":
		return "nightmare"
	case "nightmare":
		return "hell"
	}
	return ""
}

// EntryLevel is the first entry floor (clvl) of the campaign of next (0 for an unknown difficulty).
func EntryLevel(next string) int {
	switch next {
	case "nightmare":
		return NightmareAll(false).Entries[0].MinLevel
	case "hell":
		return HellAll(false).Entries[0].MinLevel
	}
	return 0
}
