// Package savingspot is the per-hero savings pot of ADR 0046 (owner pricing, 2026-12-27): a share of the gold a hero earns is
// set aside, upkeep first, and only automation buys (gold-priced rows) can spend it. The pot is a ledger, not a second purse:
// the stash gold stays where it is, the pot says how much of it is reserved for buys and is the amount a buy may take
// (docs/savings-pot.md). The ledger is append-only and idempotent by key; the balance is replayed, never stored.
package savingspot

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	savingspotdata "d2lod-bot/data/savingspot"
)

// FileName is the pot's ledger inside the hero's state dir.
const FileName = "savings-pot.jsonl"

// ErrInsufficient is returned by Spend when the pot holds less than the price.
var ErrInsufficient = errors.New("savingspot: the pot holds less than the price")

// RatePct reads the shipped share of income (percent, 0 to 100) from data/savingspot/savingspot.json.
func RatePct() (int, error) {
	var f struct {
		RatePct int `json:"ratePct"`
	}
	if err := json.Unmarshal(savingspotdata.JSON, &f); err != nil {
		return 0, fmt.Errorf("savingspot data: %w", err)
	}
	if f.RatePct < 0 || f.RatePct > 100 {
		return 0, fmt.Errorf("savingspot data: ratePct %d outside 0 to 100", f.RatePct)
	}
	return f.RatePct, nil
}

// Entry is one ledger line.
type Entry struct {
	Kind   string `json:"kind"` // credit | spend
	Amount int    `json:"amount"`
	Key    string `json:"key"` // unique over the file: a repeated key books once
	At     string `json:"at"`  // RFC 3339
	Note   string `json:"note,omitempty"`
}

// Pot is one hero's ledger. Safe for concurrent use inside one process.
type Pot struct {
	Path string
	mu   sync.Mutex
}

func (p *Pot) read() ([]Entry, error) {
	b, err := os.ReadFile(p.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("savingspot: %w", err)
	}
	var out []Entry
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Key == "" || e.Amount <= 0 || e.Kind != "credit" && e.Kind != "spend" {
			continue // a damaged line is skipped; the file only grows
		}
		out = append(out, e)
	}
	return out, nil
}

// Balance replays the ledger.
func (p *Pot) Balance() (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	es, err := p.read()
	n := 0
	for _, e := range es {
		if e.Kind == "credit" {
			n += e.Amount
		} else {
			n -= e.Amount
		}
	}
	return n, err
}

func (p *Pot) add(kind string, n int, key, note string, now time.Time) (bool, error) {
	if n <= 0 || key == "" {
		return false, errors.New("savingspot: an entry needs an amount above 0 and a key")
	}
	es, err := p.read()
	if err != nil {
		return false, err
	}
	bal := 0
	for _, e := range es {
		if e.Key == key {
			return false, nil // booked already
		}
		if e.Kind == "credit" {
			bal += e.Amount
		} else {
			bal -= e.Amount
		}
	}
	if kind == "spend" && bal < n {
		return false, fmt.Errorf("%w: %d in the pot, %d wanted", ErrInsufficient, bal, n)
	}
	line, _ := json.Marshal(Entry{Kind: kind, Amount: n, Key: key, At: now.UTC().Format(time.RFC3339), Note: note})
	if err := os.MkdirAll(filepath.Dir(p.Path), 0o755); err != nil {
		return false, err
	}
	fh, err := os.OpenFile(p.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer fh.Close()
	_, err = fh.Write(append(line, '\n'))
	return err == nil, err
}

// Has says whether the key is already booked (a spend that went through before a crash).
func (p *Pot) Has(key string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	es, _ := p.read()
	for _, e := range es {
		if e.Key == key {
			return true
		}
	}
	return false
}

// Credit adds n to the pot once per key. It reports whether a line was written.
func (p *Pot) Credit(key string, n int, note string, now time.Time) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.add("credit", n, key, note, now)
}

// Spend takes n from the pot once per key (a buy's order key); a repeated key takes nothing more and is not an error. A pot
// that holds less than n refuses with ErrInsufficient and books nothing.
func (p *Pot) Spend(key string, n int, note string, now time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err := p.add("spend", n, key, note, now)
	return err
}

// Feed turns the hero's gold readings into pot credits. Observe is called with the total gold the hero holds (purse plus
// stash) at each reading; a rise is income, and the share of it that is left after the upkeep reserve is set aside. A fall
// (a purchase, a repair, a payment) credits nothing and moves the baseline down, so spending is never refunded and income
// is never counted twice. The first reading after a start only sets the baseline.
type Feed struct {
	Pot     *Pot
	RatePct int
	// Reserve is the gold upkeep needs first (potions, repair, the merc revive share); income below it is not saved. nil: 0.
	Reserve func() int
	// Measured says the run is a measured one: a measured run never sets anything aside (the lab stand-in is unchanged).
	Measured bool

	seen  bool
	last  int
	carry int // income percent points left over from rounding, in hundredths of a gold
	seq   int
}

// Observe records one gold reading and returns the gold credited to the pot by it.
func (f *Feed) Observe(gold int, now time.Time) (int, error) {
	if f == nil || f.Pot == nil || f.Measured {
		return 0, nil
	}
	if !f.seen {
		f.seen, f.last = true, gold
		return 0, nil
	}
	delta := gold - f.last
	f.last = gold
	if delta <= 0 {
		return 0, nil
	}
	free := gold
	if f.Reserve != nil {
		free = gold - f.Reserve()
	}
	income := min(delta, max(free, 0))
	if income <= 0 || f.RatePct <= 0 {
		return 0, nil
	}
	f.carry += income * f.RatePct
	credit := f.carry / 100
	f.carry %= 100
	if credit <= 0 {
		return 0, nil
	}
	f.seq++
	key := fmt.Sprintf("income/%d/%d", now.UnixNano(), f.seq)
	if _, err := f.Pot.Credit(key, credit, "income", now); err != nil {
		return 0, err
	}
	return credit, nil
}
