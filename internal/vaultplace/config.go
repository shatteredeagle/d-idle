// Package vaultplace is the pure placer of the vault tabs (design docs/design/vault-tabs-2026-11-28.md, card
// tabplace): given an item, its footprint, the tabs in the player's order, their occupancy and the main-tab filter, it
// answers where the item goes, that it is ignored, or that it has nowhere to go. It holds no state and does no I/O
// beyond loading its data file (data/vault/tabs.json); the store (card tabstore) applies the answer.
package vaultplace

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
)

// Config is data/vault/tabs.json. Every number in it is a placeholder (U) the user owns.
type Config struct {
	V             int               `json:"v"`
	Grid          Grid              `json:"grid"`
	StackDepth    int               `json:"stackDepth"`
	Stackable     []string          `json:"stackable"`     // type codes whose items stack in grid tabs
	PlainOverflow bool              `json:"plainOverflow"` // plain tabs catch what the main tab cannot fit (user answer 2026-11-28)
	Start         []Tab             `json:"start"`
	Rarity        map[string]string `json:"rarity"` // game quality (1..8) to a rarity word
	Rows          []Row             `json:"rows"`
	OtherRow      string            `json:"otherRow"`
	Gems          GemTable          `json:"gems"`
	Currency      []CurrencyDef     `json:"currency"`
	Prices        Prices            `json:"prices"`
}

// Grid is the size of a grid tab in cells.
type Grid struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// Row is one row of the filter and affinity grid: an id and the type codes it covers. NoRarity rows (gems, runes)
// have one tick and ignore the item's rarity.
type Row struct {
	ID       string   `json:"id"`
	Types    []string `json:"types"`
	NoRarity bool     `json:"noRarity,omitempty"`
}

// GemTable names the gem type and grade type codes for the filter's gem sub-grid and the gem tab's cap.
type GemTable struct {
	Types  []string `json:"types"`
	Grades []string `json:"grades"`
}

// CurrencyDef is a currency tab kind: what it accepts and how its per-type cap counts.
// CapBy "gemtype" counts units per gem type across grades; "code" counts per base code (one rune).
type CurrencyDef struct {
	ID      string   `json:"id"`
	Accepts []string `json:"accepts"`
	CapBy   string   `json:"capBy"`
	Caps    []int    `json:"caps"` // by cap tier, tier 1 first
}

// Prices are the shop prices in gold (card tabshop reads them; the placer does not).
type Prices struct {
	PlainTabs   []int            `json:"plainTabs"`
	Affinity    []int            `json:"affinity"` // tier A, B, C
	CurrencyTab map[string]int   `json:"currencyTab"`
	CapTiers    map[string][]int `json:"capTiers"` // tier 2, 3, ...
}

// Rarity words. Unknown (quality 0 or unmapped) is "".
const (
	Plain  = "plain"
	Magic  = "magic"
	Rare   = "rare"
	Set    = "set"
	Unique = "unique"
)

var rarities = []string{Plain, Magic, Rare, Set, Unique}

// maxStashGold is the stash gold limit (V docs/vault.md); no price may exceed it.
const maxStashGold = 2_500_000

// LoadFile reads and validates a tabs table.
func LoadFile(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("vault tabs table: %w", err)
	}
	return Parse(b)
}

// Parse validates a tabs table.
func Parse(b []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("vault tabs table: %w", err)
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("vault tabs table: %w", err)
	}
	return &c, nil
}

func (c *Config) validate() error {
	if c.V != 1 {
		return fmt.Errorf("version %d, want 1", c.V)
	}
	if c.Grid.Cols <= 0 || c.Grid.Rows <= 0 {
		return fmt.Errorf("bad grid %dx%d", c.Grid.Cols, c.Grid.Rows)
	}
	if c.StackDepth < 1 {
		return fmt.Errorf("bad stackDepth %d", c.StackDepth)
	}
	mains := 0
	ids := map[string]bool{}
	for _, t := range c.Start {
		if t.ID == "" || ids[t.ID] {
			return fmt.Errorf("start tab id %q empty or repeated", t.ID)
		}
		ids[t.ID] = true
		switch t.Kind {
		case KindMain:
			mains++
		case KindPlain:
		default:
			return fmt.Errorf("start tab %q: kind %q (only main and plain)", t.ID, t.Kind)
		}
	}
	if mains != 1 {
		return fmt.Errorf("%d main tabs in start, want 1", mains)
	}
	for q, r := range c.Rarity {
		if n, err := strconv.Atoi(q); err != nil || n < 1 {
			return fmt.Errorf("rarity key %q", q)
		}
		if !slices.Contains(rarities, r) {
			return fmt.Errorf("rarity word %q", r)
		}
	}
	rows := map[string]bool{}
	for _, r := range c.Rows {
		if r.ID == "" || rows[r.ID] || len(r.Types) == 0 {
			return fmt.Errorf("row %q empty, repeated or without types", r.ID)
		}
		rows[r.ID] = true
	}
	if c.OtherRow == "" || rows[c.OtherRow] {
		return fmt.Errorf("otherRow %q empty or a real row", c.OtherRow)
	}
	cur := map[string]bool{}
	for _, d := range c.Currency {
		if d.ID == "" || cur[d.ID] || len(d.Accepts) == 0 || len(d.Caps) == 0 {
			return fmt.Errorf("currency %q incomplete or repeated", d.ID)
		}
		if d.CapBy != "gemtype" && d.CapBy != "code" {
			return fmt.Errorf("currency %q: capBy %q", d.ID, d.CapBy)
		}
		if d.CapBy == "gemtype" && len(c.Gems.Types) == 0 {
			return fmt.Errorf("currency %q counts by gem type but gems.types is empty", d.ID)
		}
		for i, n := range d.Caps {
			if n < 1 || (i > 0 && n < d.Caps[i-1]) {
				return fmt.Errorf("currency %q: caps must be positive and rising", d.ID)
			}
		}
		cur[d.ID] = true
	}
	return c.Prices.validate()
}

func (p Prices) validate() error {
	all := slices.Concat(p.PlainTabs, p.Affinity)
	for _, v := range p.CurrencyTab {
		all = append(all, v)
	}
	for _, v := range p.CapTiers {
		all = append(all, v...)
	}
	for _, v := range all {
		if v < 0 || v > maxStashGold {
			return fmt.Errorf("price %d outside 0..%d", v, maxStashGold)
		}
	}
	return nil
}

// StartTabs returns a fresh copy of the starting tabs with the grid size filled in.
func (c *Config) StartTabs() []Tab {
	out := make([]Tab, len(c.Start))
	for i, t := range c.Start {
		t.Cols, t.Rows = c.Grid.Cols, c.Grid.Rows
		out[i] = t
	}
	return out
}

// PlainTabPrice is the price of the k-th bought plain tab (k from 1); ok is false past the last one.
func (c *Config) PlainTabPrice(k int) (int, bool) {
	if k < 1 || k > len(c.Prices.PlainTabs) {
		return 0, false
	}
	return c.Prices.PlainTabs[k-1], true
}

func (c *Config) currency(id string) *CurrencyDef {
	for i := range c.Currency {
		if c.Currency[i].ID == id {
			return &c.Currency[i]
		}
	}
	return nil
}
