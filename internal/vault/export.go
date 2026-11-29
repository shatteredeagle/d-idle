package vault

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
)

// Export versions (docs/vault.md): 1 is the item list; 2 (tabs on, card tabstore) adds the tabs and each record's position.
// An older binary refuses version 2 by its version check, so a tabs-off export stays version 1.
const (
	ExportVersion     = 1
	ExportVersionTabs = 2
)

// Import limits: a hand-made file must not exhaust memory.
const (
	MaxImportBytes = 64 << 20
	MaxImportItems = 5000
)

type exportItem struct {
	Item
	At *At `json:"at,omitempty"`
}

type exportFile struct {
	Version int          `json:"version"`
	Hero    string       `json:"hero"`
	Tabs    []Tab        `json:"tabs,omitempty"`
	Items   []exportItem `json:"items"`
}

// Export writes the live records (oldest first) as one JSON document; with tabs on, version 2 with tabs and positions.
func (s *Store) Export(w io.Writer) error {
	recs, _ := s.Query(Filter{Order: "old"})
	ef := exportFile{Version: ExportVersion, Hero: s.hero, Items: make([]exportItem, len(recs))}
	tabs := s.TabsOn()
	if tabs {
		ef.Version, ef.Tabs = ExportVersionTabs, s.Tabs()
	}
	for i := range recs {
		ef.Items[i].Item = recs[i].Item
		ef.Items[i].Sealed = "" // unpaid affixes are not handed out in a file either
		if tabs {
			ef.Items[i].At = recs[i].At
		}
	}
	return json.NewEncoder(w).Encode(ef)
}

// ImportResult counts what happened to each item. Unplaced counts version 2 items whose position did not fit here (they
// are on the shelf).
type ImportResult struct {
	Added, Duplicate, Rejected, Blocked, Unplaced int
}

// Import validates the whole file first (version, size, every item) and only then adds. Items go through the
// normal Add path: dedupe applies (with tabs on by count: a copy the vault holds already is a duplicate, while the units of a stack are restored as units), capacity is
// respected with tabs off, and import never trims (it stops at "full" and counts the rest as Blocked). With tabs on an
// item keeps its exported position when that tab exists here and the place is free, else it goes to the shelf; the
// file's tab list is informational (tabs are bought, not imported). The hero in the file is informational: items are
// stored under this vault's hero.
func (s *Store) Import(r io.Reader) (ImportResult, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxImportBytes+1))
	if err != nil {
		return ImportResult{}, err
	}
	if len(b) > MaxImportBytes {
		return ImportResult{}, ErrTooLarge
	}
	var ef exportFile
	if err := json.Unmarshal(b, &ef); err != nil {
		return ImportResult{}, fmt.Errorf("vault import: %w", err)
	}
	if ef.Version != ExportVersion && ef.Version != ExportVersionTabs {
		return ImportResult{}, fmt.Errorf("vault import: unsupported version %d", ef.Version)
	}
	if len(ef.Items) > MaxImportItems {
		return ImportResult{}, ErrTooLarge
	}
	for i := range ef.Items {
		if err := s.check(&ef.Items[i].Item); err != nil {
			return ImportResult{}, fmt.Errorf("vault import: item %d: %w", i, err)
		}
	}
	var res ImportResult
	tabs := s.TabsOn()
	s.mu.Lock()
	held := maps.Clone(s.liveN) // with tabs on, the copies the vault holds already: a re-import adds nothing
	s.mu.Unlock()
	for _, it := range ef.Items {
		if h := hashOf(it.Raw); tabs && held[h] > 0 {
			held[h]--
			res.Duplicate++
			continue
		}
		s.mu.Lock()
		full := !tabs && s.live >= s.capacity()
		s.mu.Unlock()
		if full {
			res.Blocked++
			continue
		}
		var at *At
		if tabs {
			at = it.At
		}
		_, err := s.add(it.Item, at, 0, !tabs)
		if at != nil && PlaceKind(err) != "" {
			res.Unplaced++
			_, err = s.add(it.Item, nil, 0, !tabs)
		}
		switch err {
		case nil:
			res.Added++
		case ErrDuplicate:
			res.Duplicate++
		default:
			return res, err
		}
	}
	return res, nil
}
