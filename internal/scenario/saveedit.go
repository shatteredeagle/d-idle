package scenario

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/cheat/d2s"
)

// SaveEdit is pre.save_edit: an edit of the hero's .d2s file made OFFLINE, after the prep game has saved and quit and before
// the bot's game starts. No game memory is written. It is a SETUP-class write (ADR 0014, docs/cheats.md): the runner ledgers
// it with a reason in the setup ledger, and the setup is tagged CHEATED and "save-edit" (mechanics only, never a gate).
// V: the header offsets are internal/cheat/d2s (progression 0x25, difficulty bytes 0xa8+d with bit 7 = active, quest words
// 48 per difficulty), read back byte-exact by the d2s tests.
type SaveEdit struct {
	// Progression is the header byte 0x25 (the highest difficulty the character may enter: 0 none, 5 Normal done, 10 Nightmare
	// done, 15 Hell done; U for the in-between values). Nil leaves it alone.
	Progression *int `json:"progression,omitempty"`
	// Difficulty makes that difficulty the active one (normal, nightmare, hell) standing in Act (0 to 4); empty leaves the
	// difficulty bytes alone.
	Difficulty string `json:"difficulty,omitempty"`
	Act        int    `json:"act,omitempty"`
	// Quests are quest words written into the save, one per record (a record is the word index 0-47 of the difficulty).
	Quests []SaveQuest `json:"quests,omitempty"`
}

// SaveQuest is one quest word of one difficulty's block.
type SaveQuest struct {
	Difficulty string `json:"difficulty"` // normal, nightmare, hell
	Record     int    `json:"record"`
	Word       uint16 `json:"word"`
}

func (e SaveEdit) isZero() bool {
	return e.Progression == nil && e.Difficulty == "" && e.Act == 0 && len(e.Quests) == 0
}

func difficultyIndex(name string) (int, error) {
	switch strings.ToLower(name) {
	case "normal":
		return 0, nil
	case "nightmare":
		return 1, nil
	case "hell":
		return 2, nil
	}
	return 0, fmt.Errorf("difficulty %q (want normal, nightmare or hell)", name)
}

// Validate refuses what ApplySaveEdit would refuse, so a scenario file fails at load and not in the middle of a run.
func (e SaveEdit) Validate() error {
	if e.isZero() {
		return fmt.Errorf("empty (set progression, difficulty or quests)")
	}
	if e.Progression != nil && (*e.Progression < 0 || *e.Progression > 255) {
		return fmt.Errorf("progression %d (one byte)", *e.Progression)
	}
	if e.Difficulty == "" && e.Act != 0 {
		return fmt.Errorf("act %d without a difficulty", e.Act)
	}
	if e.Difficulty != "" {
		if _, err := difficultyIndex(e.Difficulty); err != nil {
			return err
		}
		if e.Act < 0 || e.Act > 4 {
			return fmt.Errorf("act %d (want 0 to 4)", e.Act)
		}
	}
	seen := map[[2]int]bool{}
	for _, q := range e.Quests {
		d, err := difficultyIndex(q.Difficulty)
		if err != nil {
			return err
		}
		if q.Record < 0 || q.Record >= d2s.QuestWords {
			return fmt.Errorf("quest record %d (want 0 to %d)", q.Record, d2s.QuestWords-1)
		}
		if seen[[2]int{d, q.Record}] {
			return fmt.Errorf("quest record %d of %s twice", q.Record, q.Difficulty)
		}
		seen[[2]int{d, q.Record}] = true
	}
	return nil
}

// Lines describes the edit for the setup ledger, one line per write, in the order ApplySaveEdit does them.
func (e SaveEdit) Lines() []string {
	var out []string
	if e.Progression != nil {
		out = append(out, fmt.Sprintf("save-edit progression=%d", *e.Progression))
	}
	if e.Difficulty != "" {
		out = append(out, fmt.Sprintf("save-edit difficulty=%s act=%d", e.Difficulty, e.Act))
	}
	for _, q := range e.Quests {
		out = append(out, fmt.Sprintf("save-edit quest %s record %d = 0x%04x", q.Difficulty, q.Record, q.Word))
	}
	return out
}

// ApplySaveEdit returns the save bytes with the edit applied (size and checksum recomputed by the d2s package) and does
// not touch its input. It is pure: the runner reads and writes the file around it.
func ApplySaveEdit(b []byte, e SaveEdit) ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, fmt.Errorf("save edit: %w", err)
	}
	f, err := d2s.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("save edit: %w", err)
	}
	if e.Progression != nil {
		f.SetProgression(byte(*e.Progression))
	}
	if e.Difficulty != "" {
		d, _ := difficultyIndex(e.Difficulty)
		if err := f.SetActive(d, e.Act); err != nil {
			return nil, fmt.Errorf("save edit: %w", err)
		}
	}
	for _, q := range e.Quests {
		d, _ := difficultyIndex(q.Difficulty)
		if err := f.SetQuestWord(d, q.Record, q.Word); err != nil {
			return nil, fmt.Errorf("save edit: %w", err)
		}
	}
	out := f.Bytes()
	if _, err := d2s.Parse(out); err != nil {
		return nil, fmt.Errorf("save edit: result does not parse back: %w", err)
	}
	return out, nil
}

// validateSaveEdit is the scenario-level half of the rules, run by Scenario.Validate.
func (s Scenario) validateSaveEdit() error {
	se := s.Pre.SaveEdit
	if se == nil {
		return nil
	}
	at := "scenario " + s.ID + ": pre.save_edit"
	if err := se.Validate(); err != nil {
		return fmt.Errorf("%s: %w", at, err)
	}
	if s.Pre.Start == StartField {
		return fmt.Errorf("%s needs a town start (a field start keeps its game open; the file is edited between two games)", at)
	}
	return nil
}
