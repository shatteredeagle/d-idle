package didleupdate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Journal states (design 7 and 8).
const (
	stSwapping   = "swapping"
	stSwapped    = "swapped"
	stCommitted  = "committed"
	stRolledBack = "rolledback"
)

// ErrJournalCorrupt: the journal exists but cannot be trusted.
var ErrJournalCorrupt = errors.New("swap journal is corrupt")

// JournalItem is one program item of a swap. HadOld: the live item existed
// and is moved to .upd/old. InNew: the source generation has it.
type JournalItem struct {
	Name   string `json:"name"`
	HadOld bool   `json:"had_old"`
	InNew  bool   `json:"in_new"`
}

// Journal is .upd/journal.json. Done is informational: recovery decides by
// looking at both sides of every rename, so a kill between a rename and the
// journal write loses nothing.
type Journal struct {
	From  string        `json:"from"`
	To    string        `json:"to"`
	Src   string        `json:"src"` // folder under .upd holding the generation to install
	Items []JournalItem `json:"items"`
	Done  []string      `json:"done"`
	State string        `json:"state"`
}

func journalPath(bundle string) string { return StagePath(bundle, journalName) }

// writeJournal replaces the journal atomically (tmp file, fsync, rename).
func writeJournal(fs FS, bundle string, j *Journal) error {
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	tmp := journalPath(bundle) + ".tmp"
	if err := fs.WriteFileSync(tmp, b); err != nil {
		return err
	}
	return fs.Rename(tmp, journalPath(bundle))
}

// readJournal returns (nil, nil) when there is none.
func readJournal(fs FS, bundle string) (*Journal, error) {
	b, err := fs.ReadFile(journalPath(bundle))
	if err != nil {
		if ok, _ := fs.Exists(journalPath(bundle)); !ok {
			return nil, nil
		}
		return nil, err
	}
	var j Journal
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil || dec.More() {
		return nil, fmt.Errorf("%w: unreadable", ErrJournalCorrupt)
	}
	switch j.State {
	case stSwapping, stSwapped, stCommitted, stRolledBack:
	default:
		return nil, fmt.Errorf("%w: state %q", ErrJournalCorrupt, j.State)
	}
	if j.From == "" || j.To == "" || !safeSeg(j.Src) {
		return nil, fmt.Errorf("%w: incomplete", ErrJournalCorrupt)
	}
	for _, it := range j.Items {
		if !programItems[it.Name] {
			return nil, fmt.Errorf("%w: item %q", ErrJournalCorrupt, it.Name)
		}
	}
	return &j, nil
}

// safeSeg: a single folder name under .upd ("new" or "prev-<version>").
func safeSeg(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, "/\\:")
}

func decodeStrict(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		return errors.New("malformed json")
	}
	return nil
}
