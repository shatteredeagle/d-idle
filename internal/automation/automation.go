// Package automation is the earned-automation framework of ADR 0036: which player choices the bot may make for a hero,
// unlocked by a hero feat (a boss killed on a difficulty) or, once enough heroes of the account have the same feat, for every
// hero of the account. The catalog is data (data/unlocks/automations.json); the account ledger is an append-only file;
// each unlocked automation is a per-hero switch, default On. docs/automation-unlocks.md.
package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	unlockdata "d2lod-bot/data/unlocks"
	"d2lod-bot/internal/quest"
)

// Feat is what a hero has to have done. Kind boss_killed is the only one so far.
type Feat struct {
	Kind       string `json:"kind"`
	Boss       string `json:"boss"`
	Difficulty int    `json:"difficulty"` // 0 normal, 1 nightmare, 2 hell
}

// Key is the ledger key of the feat.
func (f Feat) Key() string { return fmt.Sprintf("%s:%s:%d", f.Kind, f.Boss, f.Difficulty) }

// Row kinds (ADR 0046 item 3): a grant row is turned on by its feat; a buy row is only opened by it and then bought.
const (
	KindGrant = "grant"
	KindBuy   = "buy"
)

// Tree branches (docs/ui-unlock-tree.md): the tech tree has a tab per branch.
const (
	BranchAutomation = "automation"
	BranchCap        = "cap"
	BranchView       = "view"
)

// Pos is the grid cell of a node in the tech tree (data, never a layout literal in the view).
type Pos struct {
	Col int `json:"col"`
	Row int `json:"row"`
}

// Price is one way to buy a buy row: gold for the hero or Ether for the account (ADR 0046 item 2).
type Price struct {
	Currency string `json:"currency"` // gold | ether
	Amount   int    `json:"amount"`
	Scope    string `json:"scope"` // hero | account
}

// Automation is one earned automation.
type Automation struct {
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	Text       string             `json:"text"`
	UnlockText string             `json:"unlock_text"`
	Feat       Feat               `json:"feat"`
	Kind       string             `json:"kind"`                  // grant | buy
	Branch     string             `json:"branch,omitempty"`      // tree tab; absent means automation
	Pos        *Pos               `json:"pos,omitempty"`         // tree cell; absent means the view auto-flows the node
	Prereq     []string           `json:"prereq,omitempty"`      // ids of the nodes that lead to this one (the edges)
	Prices     []Price            `json:"prices,omitempty"`      // buy rows only
	PricesNote string             `json:"prices_note,omitempty"` // PLACEHOLDER when the owner has not set the prices (parked in ADR 0046)
	Note       string             `json:"note,omitempty"`        // for maintainers: the data comment (a rung flagged TBD)
	Knobs      map[string]float64 `json:"knobs"`                 // laid into the hero's tuning while the automation is unlocked and switched on
}

// StatePlanned is the state of every planned node: no engine, never unlocked, bought or laid (the wire says "planned").
const StatePlanned = "planned"

// Planned is a deferred automation of ADR 0046 item 6: a node of the tree with no feature behind it yet. It lays no knob, is
// never unlocked or bought, and ships its real row with its feature card.
type Planned struct {
	State      string   `json:"state,omitempty"` // "planned" (the only value; Parse fills it): the tree draws a node with no engine behind it
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Teaser     string   `json:"teaser"`
	Feat       Feat     `json:"feat"`
	Kind       string   `json:"kind"`
	Branch     string   `json:"branch,omitempty"`
	Pos        *Pos     `json:"pos,omitempty"`
	Prereq     []string `json:"prereq,omitempty"`
	Prices     []Price  `json:"prices,omitempty"`
	PricesNote string   `json:"prices_note,omitempty"`
}

// Catalog is automations.json.
type Catalog struct {
	Schema         string       `json:"schema"`
	Doc            string       `json:"doc"`
	AccountHeroes  int          `json:"account_heroes"`  // N: weighted heroes with the same feat that unlock it for the account
	HardcoreWeight int          `json:"hardcore_weight"` // what a hardcore hero counts toward N (softcore counts 1); absent means 2
	Automations    []Automation `json:"automations"`
	Planned        []Planned    `json:"planned,omitempty"`
}

// DefaultHardcoreWeight is used when the catalog omits hardcore_weight (owner decision 2026-12-09: hardcore counts double).
const DefaultHardcoreWeight = 2

// Schema is the catalog schema string.
const Schema = "unlock.automations/1"

// Shipped is the embedded catalog.
func Shipped() (Catalog, error) { return Parse(unlockdata.AutomationsJSON) }

// Parse reads and validates a catalog strictly.
func Parse(b []byte) (Catalog, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var c Catalog
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("automation: catalog: %w", err)
	}
	if c.Schema != Schema {
		return c, fmt.Errorf("automation: catalog schema %q, want %q", c.Schema, Schema)
	}
	if c.AccountHeroes < 1 {
		return c, fmt.Errorf("automation: account_heroes %d, want at least 1", c.AccountHeroes)
	}
	if c.HardcoreWeight == 0 {
		c.HardcoreWeight = DefaultHardcoreWeight
	}
	if c.HardcoreWeight < 1 {
		return c, fmt.Errorf("automation: hardcore_weight %d, want at least 1", c.HardcoreWeight)
	}
	if len(c.Automations) == 0 {
		return c, fmt.Errorf("automation: catalog lists no automation")
	}
	seen := map[string]bool{}
	for _, a := range c.Automations {
		switch {
		case a.ID == "" || a.Title == "" || a.UnlockText == "":
			return c, fmt.Errorf("automation: an entry lacks id, title or unlock_text: %+v", a)
		case seen[a.ID]:
			return c, fmt.Errorf("automation: duplicate id %q", a.ID)
		case len(a.Knobs) == 0:
			return c, fmt.Errorf("automation: %q turns on no knob", a.ID)
		}
		if err := checkNode(a.ID, a.Feat, true, a.Kind, a.Branch, a.Prices, a.Pos); err != nil {
			return c, err
		}
		seen[a.ID] = true
	}
	for i, p := range c.Planned {
		switch {
		case p.ID == "" || p.Title == "" || p.Teaser == "":
			return c, fmt.Errorf("automation: a planned entry lacks id, title or teaser: %+v", p)
		case seen[p.ID]:
			return c, fmt.Errorf("automation: duplicate id %q", p.ID)
		}
		if err := checkNode(p.ID, p.Feat, false, p.Kind, p.Branch, p.Prices, p.Pos); err != nil {
			return c, err
		}
		if p.State != "" && p.State != StatePlanned {
			return c, fmt.Errorf("automation: planned entry %q has state %q, want %q", p.ID, p.State, StatePlanned)
		}
		c.Planned[i].State = StatePlanned
		seen[p.ID] = true
	}
	if err := checkEdges(c, seen); err != nil {
		return c, err
	}
	return c, nil
}

// Find returns the automation with id.
func (c Catalog) Find(id string) (Automation, bool) {
	for _, a := range c.Automations {
		if a.ID == id {
			return a, true
		}
	}
	return Automation{}, false
}

// Feats lists the distinct feats of the catalog, sorted by key. A planned row's feat is listed when its boss has a kill word
// to read (Baal today): feats are the account's persistent achievements (ADR 0046 item 3), so the ledger starts keeping them
// before the row ships; a boss with no word yet (Duriel, Mephisto, Diablo) is not read.
func (c Catalog) Feats() []Feat {
	m := map[string]Feat{}
	for _, a := range c.Automations {
		m[a.Feat.Key()] = a.Feat
	}
	for _, p := range c.Planned {
		if quest.BossQuest(p.Feat.Boss) != "" {
			m[p.Feat.Key()] = p.Feat
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]Feat, len(keys))
	for i, k := range keys {
		out[i] = m[k]
	}
	return out
}

// AllKnobs is every knob any automation lays, with the value it has when unlocked.
func (c Catalog) AllKnobs() map[string]float64 {
	m := map[string]float64{}
	for _, a := range c.Automations {
		for k, v := range a.Knobs {
			m[k] = v
		}
	}
	return m
}

// checkNode validates one node. A real row (strict) needs a boss with a kill word (quest.BossQuest); a planned row may name a
// boss whose word is not read yet (Duriel, Mephisto, Diablo): its feat is never observed until its feature card makes it real.
func checkNode(id string, f Feat, strict bool, kind, branch string, prices []Price, pos *Pos) error {
	if f.Kind != "boss_killed" || f.Boss == "" || strict && quest.BossQuest(f.Boss) == "" || f.Difficulty < 0 || f.Difficulty > 2 {
		return fmt.Errorf("automation: %q has an unsupported feat %+v", id, f)
	}
	switch kind {
	case KindGrant:
		if len(prices) != 0 {
			return fmt.Errorf("automation: %q is a grant row and has prices", id)
		}
	case KindBuy:
		if len(prices) == 0 {
			return fmt.Errorf("automation: %q is a buy row and has no price", id)
		}
		for _, p := range prices {
			okCur := p.Currency == "gold" && p.Scope == "hero" || p.Currency == "ether" && p.Scope == "account"
			if !okCur || p.Amount < 1 {
				return fmt.Errorf("automation: %q has a bad price %+v (gold is per hero, ether per account, amount at least 1)", id, p)
			}
		}
	default:
		return fmt.Errorf("automation: %q has kind %q, want grant or buy", id, kind)
	}
	switch branch {
	case "", BranchAutomation, BranchCap, BranchView:
	default:
		return fmt.Errorf("automation: %q has branch %q, want automation, cap or view", id, branch)
	}
	if pos != nil && (pos.Col < 0 || pos.Row < 0) {
		return fmt.Errorf("automation: %q has a negative pos %+v", id, *pos)
	}
	return nil
}

// checkEdges: every prereq names a node of the file, none names itself, and the edges have no cycle; two nodes of one branch
// never share a cell.
func checkEdges(c Catalog, ids map[string]bool) error {
	edges := map[string][]string{}
	cell := map[string]string{}
	add := func(id, branch string, pre []string, pos *Pos) error {
		for _, p := range pre {
			if p == id || !ids[p] {
				return fmt.Errorf("automation: %q has prereq %q, which is itself or not a node of the file", id, p)
			}
		}
		edges[id] = pre
		if pos != nil {
			if branch == "" {
				branch = BranchAutomation
			}
			k := fmt.Sprintf("%s:%d:%d", branch, pos.Col, pos.Row)
			if other, dup := cell[k]; dup {
				return fmt.Errorf("automation: %q and %q share the cell %s", id, other, k)
			}
			cell[k] = id
		}
		return nil
	}
	for _, a := range c.Automations {
		if err := add(a.ID, a.Branch, a.Prereq, a.Pos); err != nil {
			return err
		}
	}
	for _, p := range c.Planned {
		if err := add(p.ID, p.Branch, p.Prereq, p.Pos); err != nil {
			return err
		}
	}
	state := map[string]int{} // 1 on the path, 2 done
	var visit func(string) bool
	visit = func(id string) bool {
		switch state[id] {
		case 1:
			return false
		case 2:
			return true
		}
		state[id] = 1
		for _, p := range edges[id] {
			if !visit(p) {
				return false
			}
		}
		state[id] = 2
		return true
	}
	for id := range edges {
		if !visit(id) {
			return fmt.Errorf("automation: the prereq edges have a cycle through %q", id)
		}
	}
	return nil
}
