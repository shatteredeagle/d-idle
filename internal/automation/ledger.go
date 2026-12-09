package automation

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// LedgerFile is the account ledger's name in the data dir (paths.Layout.Root): one JSON object per line, append-only.
const LedgerFile = "account-feats.jsonl"

// Entry is one observed feat. The bot writes it the first time it sees the feat on a hero; nothing rewrites or removes it, so
// a deleted hero still counts toward the account scope (the achievement happened). A hardcore hero counts Catalog.HardcoreWeight
// toward the account threshold, a softcore one 1; a line without the field (written before the weight existed) is softcore.
type Entry struct {
	Hero     string `json:"hero"`
	Feat     string `json:"feat"` // Feat.Key()
	Hardcore bool   `json:"hardcore,omitempty"`
	At       string `json:"at"` // RFC 3339
}

// Ledger is the file. Safe for concurrent use inside one process.
type Ledger struct {
	Path string
	mu   sync.Mutex
}

// Entries reads the ledger. A missing file is an empty ledger; a damaged line is skipped (the file only ever grows, so one bad
// line must not lock every automation).
func (l *Ledger) Entries() ([]Entry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.read()
}

func (l *Ledger) read() ([]Entry, error) {
	b, err := os.ReadFile(l.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("automation: ledger: %w", err)
	}
	var out []Entry
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Hero == "" || e.Feat == "" {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// Record appends the feat for hero unless that pair is already in the ledger. It reports whether a line was written.
func (l *Ledger) Record(hero string, f Feat, hardcore bool, now time.Time) (bool, error) {
	if hero == "" {
		return false, errors.New("automation: ledger: no hero name")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	have, err := l.read()
	if err != nil {
		return false, err
	}
	for _, e := range have {
		if e.Hero == hero && e.Feat == f.Key() {
			return false, nil
		}
	}
	line, _ := json.Marshal(Entry{Hero: hero, Feat: f.Key(), Hardcore: hardcore, At: now.UTC().Format(time.RFC3339)})
	if err := os.MkdirAll(filepath.Dir(l.Path), 0o755); err != nil {
		return false, err
	}
	fh, err := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer fh.Close()
	_, err = fh.Write(append(line, '\n'))
	return err == nil, err
}

// Heroes lists the distinct heroes that have the feat, sorted.
func Heroes(entries []Entry, f Feat) []string {
	set := map[string]bool{}
	for _, e := range entries {
		if e.Feat == f.Key() {
			set[e.Hero] = true
		}
	}
	out := make([]string, 0, len(set))
	for h := range set {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// Points is the account score for the feat: each distinct hero counts 1, or weight when its entry says hardcore.
func Points(entries []Entry, f Feat, weight int) int {
	by := map[string]int{}
	for _, e := range entries {
		if e.Feat != f.Key() {
			continue
		}
		w := 1
		if e.Hardcore {
			w = weight
		}
		if w > by[e.Hero] {
			by[e.Hero] = w
		}
	}
	n := 0
	for _, w := range by {
		n += w
	}
	return n
}
