package d2

import "errors"

// The free Akara respec token is quest word 41 of the ACTIVE difficulty's quest log (docs/design/respec-2026-11-30.md
// section 1). The bot reads it and never writes it (D8): the game sets and clears the bits.
//
// Bits (from the d2d reimplementation source, traced from game.exe, not run against it: S): claiming the Den of Evil
// reward sets 0x2002 (bits 13 and 1); using the respec sets bit 0 and clears bit 1. The one live reading (card TOWNFIX,
// docs/quest.md) saw 0x2002 with the reward paid. The "then 0x8002" after use in internal/quest/dialog.go is not
// re-measured and disagrees with the source (use clears bit 1, sets bit 0); a word with bit 0 or bit 15 set reads USED
// here, so an unclear word never opens the token (docs/quest.md, banner under the title). UNVERIFIED live: the word after use, and the Hell case of a pre-1.13 Den.
const (
	// QuestWordRespec is the index of the token in a difficulty's 48 quest words.
	QuestWordRespec = 41

	respecBitOpen  = 1 << 1
	respecBitDen   = 1 << 13
	respecBitUsed  = 1 << 0
	respecBitUsed2 = 1 << 15
)

// RespecToken is what the quest word says about the free respec of one difficulty.
type RespecToken int

const (
	// TokenUnknown: the word is neither empty, open nor used (or could not be read); ask the fallback probe.
	TokenUnknown RespecToken = iota
	// TokenClosed: the reward was not paid (word 0).
	TokenClosed
	TokenOpen
	// TokenUsed: the respec was taken.
	TokenUsed
)

func (t RespecToken) String() string {
	return [...]string{"unknown", "closed", "open", "used"}[t]
}

// RespecTokenOf classifies one quest word 41.
func RespecTokenOf(w uint16) RespecToken {
	switch {
	case w == 0:
		return TokenClosed
	case w&(respecBitUsed|respecBitUsed2) != 0:
		return TokenUsed
	case w&(respecBitOpen|respecBitDen) == respecBitOpen|respecBitDen:
		return TokenOpen
	}
	return TokenUnknown
}

// RespecToken returns the token state of difficulty diff (0 normal, 1 nightmare, 2 hell).
func (p *PlayerProgress) RespecToken(diff int) RespecToken {
	if p == nil || diff < 0 || diff > 2 {
		return TokenUnknown
	}
	return RespecTokenOf(p.Quest[diff][QuestWordRespec])
}

// ReadRespecToken reads the token of difficulty diff from the server-side player unit (FindServerPlayer). A read
// error gives TokenUnknown with the error, so the caller falls back to the Akara menu probe and never guesses.
func (r *Reader) ReadRespecToken(serverUnit uint32, diff int) (RespecToken, error) {
	if diff < 0 || diff > 2 {
		return TokenUnknown, errors.New("d2: difficulty out of range")
	}
	pr, err := r.ReadProgress(serverUnit)
	if err != nil {
		return TokenUnknown, err
	}
	return pr.RespecToken(diff), nil
}

// RespecLineProbe is the fallback of design 3.1 when the word is unreadable or unknown: whether Akara's main menu shows
// the fourth line "Reset Stat/Skill Points". Implemented by the live town step (needs the lab, not built); present
// is meaningful only when ok is true (the menu was read).
type RespecLineProbe interface {
	RespecLine() (present, ok bool)
}

// ResolveRespecToken combines the word with the optional probe: a known word wins; an unknown one asks the probe, and an
// absent or failed probe leaves it unknown (the caller treats unknown as closed, never clicks blind).
func ResolveRespecToken(word RespecToken, probe RespecLineProbe) RespecToken {
	if word != TokenUnknown || probe == nil {
		return word
	}
	if present, ok := probe.RespecLine(); ok {
		if present {
			return TokenOpen
		}
		return TokenClosed
	}
	return TokenUnknown
}
