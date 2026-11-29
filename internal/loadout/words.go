package loadout

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	loadoutdata "d2lod-bot/data/loadout"
)

// The condition words of option B (docs/design/combat-loadout-2026-11-28.md section 6, card wordsdata). The table is
// data (data/loadout/words.json); no word is a Go literal. A word only ever narrows when a slot applies. Until the
// executor card reads a word's predicate, the word is "not active yet": a slot that carries it plays as without it.

// WordsSchema names the word table document.
const WordsSchema = "didle.words/1"

// WordRevealPrefix starts the ladder row of a word's reveal: "word.<id>" in data/unlocks/ladder.json.
const WordRevealPrefix = "word."

// Word validation codes (design 3.2) beside the file codes of loadout.go.
const (
	CodeWordLocked    = "word_locked"      // the hero may not author with this word yet (not revealed, or not bought)
	CodeWordNotForUse = "word_not_for_use" // the word cannot narrow a slot of this purpose
	CodeWordNumber    = "word_number"      // a number the word does not offer
	NoteWordInactive  = "word_inactive"    // compile note: a known word the executor does not read yet
)

// predicates is the closed set of engine predicates a word may name (design 6.1, appendix B section 4).
var predicates = []string{"targetIs", "crowdAtLeast", "heroLifeBelowPct", "castsOnTargetBelow", "manaAbovePct",
	"enemyWithin", "targetDistAbove", "resting", "targetNotImmuneTo"}

// activePredicates are the predicates the executor reads. Empty: no word changes play yet (card wordsdata is
// behaviour-neutral); the executor card adds each predicate here together with its engine code.
var activePredicates = []string{}

// slotPurposes are the delivery purposes a slot can have (a passive is never slotted).
var slotPurposes = []string{"damage", "upkeep", "mark", "move", "utility"}

// WordDef is one row of the word table.
type WordDef struct {
	ID        string     `json:"id"`
	Label     string     `json:"label"`
	Phrase    string     `json:"phrase"`
	Meaning   string     `json:"meaning"`
	Applies   []string   `json:"applies"`
	Predicate string     `json:"predicate"`
	Reveal    string     `json:"reveal"`
	Price     int        `json:"price"`
	N         *WordRange `json:"n,omitempty"`
}

// WordRange is a word's number: the default and the values the player may pick.
type WordRange struct {
	Default int   `json:"default"`
	Choices []int `json:"choices"`
}

// Active reports whether the executor reads this word (false for every word today).
func (d WordDef) Active() bool { return slices.Contains(activePredicates, d.Predicate) }

// AppliesTo reports whether the word may narrow a slot of that delivery purpose.
func (d WordDef) AppliesTo(purpose string) bool { return slices.Contains(d.Applies, purpose) }

// Words is the loaded table, in file order.
type Words struct {
	Schema string    `json:"schema"`
	Note   string    `json:"note,omitempty"`
	List   []WordDef `json:"words"`
}

// ParseWords decodes and validates a word table strictly. Every error names the word and the value.
func ParseWords(b []byte) (*Words, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var w Words
	if err := dec.Decode(&w); err != nil {
		return nil, fmt.Errorf("loadout words: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("loadout words: trailing data after the object")
	}
	if w.Schema != WordsSchema {
		return nil, fmt.Errorf("loadout words: schema %q, want %q", w.Schema, WordsSchema)
	}
	if len(w.List) == 0 {
		return nil, errors.New("loadout words: the table has no word")
	}
	seen := map[string]bool{}
	for _, d := range w.List {
		if err := d.validate(); err != nil {
			return nil, fmt.Errorf("loadout words: %q: %w", d.ID, err)
		}
		if seen[d.ID] {
			return nil, fmt.Errorf("loadout words: duplicate word %q", d.ID)
		}
		seen[d.ID] = true
	}
	return &w, nil
}

func (d WordDef) validate() error {
	switch {
	case d.ID == "" || strings.ToLower(d.ID) != d.ID || strings.ContainsAny(d.ID, " ./\\\""):
		return errors.New("id must be lower case without space, dot, slash or quote")
	case d.Label == "" || d.Phrase == "":
		return errors.New("needs a label and a phrase")
	case !oneLine(d.Meaning):
		return fmt.Errorf("meaning %q must be one sentence ending with a full stop", d.Meaning)
	case len(d.Applies) == 0:
		return errors.New("applies names no purpose")
	case !slices.Contains(predicates, d.Predicate):
		return fmt.Errorf("predicate %q is not one of %v", d.Predicate, predicates)
	case d.Reveal != WordRevealPrefix+d.ID:
		return fmt.Errorf("reveal %q, want %q", d.Reveal, WordRevealPrefix+d.ID)
	case d.Price < 0:
		return fmt.Errorf("price %d is below 0", d.Price)
	}
	for _, p := range d.Applies {
		if !slices.Contains(slotPurposes, p) {
			return fmt.Errorf("applies %q is not a slot purpose %v", p, slotPurposes)
		}
	}
	if d.N != nil && (len(d.N.Choices) == 0 || !slices.Contains(d.N.Choices, d.N.Default)) {
		return fmt.Errorf("n: the default %d is not one of the choices %v", d.N.Default, d.N.Choices)
	}
	return nil
}

func oneLine(s string) bool {
	body, ok := strings.CutSuffix(strings.TrimSpace(s), ".")
	return ok && body != "" && !strings.ContainsAny(body, "!?\n") && !strings.Contains(body, ". ")
}

// Word returns the word with id.
func (w *Words) Word(id string) (WordDef, bool) {
	if w == nil {
		return WordDef{}, false
	}
	i := slices.IndexFunc(w.List, func(d WordDef) bool { return d.ID == id })
	if i < 0 {
		return WordDef{}, false
	}
	return w.List[i], true
}

var (
	shippedOnce  sync.Once
	shippedWords *Words
	shippedErr   error
)

// ShippedWords is the embedded table (parsed once).
func ShippedWords() (*Words, error) {
	shippedOnce.Do(func() { shippedWords, shippedErr = ParseWords(loadoutdata.Words) })
	return shippedWords, shippedErr
}

// slotPurpose is the delivery purpose of a slot's skill, "" when the table has no delivery for it.
func slotPurpose(caps *Caps, skill string) string {
	if row, ok := caps.Row(skill); ok && row.Delivery != nil {
		return row.Delivery.Purpose
	}
	return ""
}

// wordProblems checks the words of one slot against the table: unknown, not for this purpose, a number not offered.
func wordProblems(words *Words, caps *Caps, i int, s Slot) []Problem {
	var ps []Problem
	purpose := slotPurpose(caps, s.Skill)
	for _, w := range s.When {
		d, ok := words.Word(w.Word)
		switch {
		case !ok:
			ps = append(ps, Problem{CodeWordUnknown, i, fmt.Sprintf("the word %q is not in the word table", w.Word)})
		case purpose != "" && !d.AppliesTo(purpose):
			ps = append(ps, Problem{CodeWordNotForUse, i, fmt.Sprintf("the word %q cannot narrow %q (a %s slot)", w.Word, s.Skill, purpose)})
		case w.N != 0 && (d.N == nil || !slices.Contains(d.N.Choices, w.N)):
			ps = append(ps, Problem{CodeWordNumber, i, fmt.Sprintf("the word %q has no number %d", w.Word, w.N)})
		}
	}
	return ps
}

// CheckLocked reports word_locked for every word of a non-sealed slot that the hero may not author with (usable says
// which: revealed on this hero and bought by the account). A sealed phrase came from a preset and is never locked out.
func CheckLocked(f *File, usable func(word string) bool) error {
	var ps []Problem
	for i, s := range f.Slots {
		if s.Sealed {
			continue
		}
		for _, w := range s.When {
			if usable == nil || !usable(w.Word) {
				ps = append(ps, Problem{CodeWordLocked, i, fmt.Sprintf("the word %q is not yours to use on %q yet", w.Word, s.Skill)})
			}
		}
	}
	if len(ps) > 0 {
		return &Error{Problems: ps}
	}
	return nil
}

// wordsKnown reports whether every word is in the shipped table and none is active (an active word needs the
// executor's predicate, which Compile does not evaluate).
func wordsKnown(ws []Word) bool {
	words, err := ShippedWords()
	if err != nil {
		return false
	}
	for _, w := range ws {
		if d, ok := words.Word(w.Word); !ok || d.Active() {
			return false
		}
	}
	return true
}

var (
	tacOnce sync.Once
	tacUses []useRow
)

// Labels lists the editor labels of the slot uses the word may narrow (the uses rows of tactics.json), so the page can
// offer a word only on a fitting slot without naming a purpose.
func (d WordDef) Labels() []string {
	tacOnce.Do(func() {
		var t tactics
		if json.Unmarshal(tacticsJSON, &t) == nil {
			tacUses = t.Uses
		}
	})
	var out []string
	for _, u := range tacUses {
		if d.AppliesTo(u.Purpose) && u.Label != "" && !slices.Contains(out, u.Label) {
			out = append(out, u.Label)
		}
	}
	return out
}
