package automation

import (
	"os"
	"sync"
	"time"

	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/store"
)

// DevEnv set to 1 unlocks every automation for the process without touching the ledger, so soaks and drills can test the
// unlocked path. It is never read from a file.
const DevEnv = "DIDLE_DEV"

// Scope says how an automation is unlocked.
const (
	ScopeNone    = ""
	ScopeHero    = "hero"
	ScopeAccount = "account"
	ScopeDev     = "dev"
)

// Status is one automation as the options page shows it.
type Status struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	UnlockText string `json:"unlockText"`
	Kind       string `json:"kind,omitempty"`   // grant | buy (ADR 0046)
	Branch     string `json:"branch,omitempty"` // tree tab; automation when the row names none
	Open       bool   `json:"open,omitempty"`   // a buy row whose feat is done (hero or account scope): it can be bought
	Unlocked   bool   `json:"unlocked"`
	Scope      string `json:"scope,omitempty"` // hero, account or dev, when unlocked
	On         bool   `json:"on"`              // the per-hero switch (default On); meaningful when Unlocked
	Have       int    `json:"have"`            // account points for the feat (softcore hero 1, hardcore hero hardcore_weight)
	Need       int    `json:"need"`            // N of the account scope
	Active     bool   `json:"active"`          // unlocked and switched on: its knobs are laid
}

type switches struct {
	Off []string `json:"off,omitempty"`
}

// Gate is the unlock state of one hero.
type Gate struct {
	Cat    Catalog
	Ledger *Ledger
	Hero   func() string // the hero's name, "" until known
	Dev    bool          // DIDLE_DEV=1
	// ExtraFeats are feats other data wants kept in the account ledger beside the catalog's (the play-time cap steps, ADR 0046 item
	// 4). Only a boss with a kill word is read; the rest are skipped, never an error.
	ExtraFeats []Feat
	// Buys is the purchase ledger (gold for a hero, Ether for the account); nil means nothing was bought.
	Buys *Purchases
	// Bought overrides Buys when set (fixtures and tests).
	Bought func(id string) bool
	file   *store.File[switches]
	mu     sync.Mutex
}

// NewGate builds a gate. swPath is the per-hero switch file ("" keeps the switches in memory only).
func NewGate(cat Catalog, led *Ledger, hero func() string, swPath string, getenv func(string) string) *Gate {
	if getenv == nil {
		getenv = os.Getenv
	}
	g := &Gate{Cat: cat, Ledger: led, Hero: hero, Dev: getenv(DevEnv) == "1"}
	if swPath != "" {
		g.file = &store.File[switches]{Path: swPath, Version: 1}
	}
	return g
}

func (g *Gate) off() map[string]bool {
	m := map[string]bool{}
	if g.file == nil {
		return m
	}
	s, _, err := g.file.Load()
	if err != nil {
		return m
	}
	for _, id := range s.Off {
		m[id] = true
	}
	return m
}

// Statuses is every automation for the current hero.
func (g *Gate) Statuses() []Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	var entries []Entry
	if g.Ledger != nil {
		entries, _ = g.Ledger.Entries()
	}
	hero := ""
	if g.Hero != nil {
		hero = g.Hero()
	}
	off := g.off()
	out := make([]Status, 0, len(g.Cat.Automations))
	for _, a := range g.Cat.Automations {
		heroes := Heroes(entries, a.Feat)
		pts := Points(entries, a.Feat, g.Cat.HardcoreWeight)
		s := Status{ID: a.ID, Title: a.Title, Text: a.Text, UnlockText: a.UnlockText, Kind: a.Kind, Branch: a.Branch, Have: pts, Need: g.Cat.AccountHeroes, On: !off[a.ID]}
		featHero := hero != "" && contains(heroes, hero)
		featAcct := pts >= g.Cat.AccountHeroes
		switch {
		case g.Dev:
			s.Unlocked, s.Scope = true, ScopeDev
		case a.Kind == KindBuy:
			// A feat only opens a buy row; it is on after a purchase. Any hero with the feat opens it for every hero.
			s.Open = pts > 0
			if sc := g.owns(a.ID, hero); s.Open && sc != "" {
				s.Unlocked, s.Scope = true, sc
			}
		case featHero:
			s.Unlocked, s.Scope = true, ScopeHero
		case featAcct:
			s.Unlocked, s.Scope = true, ScopeAccount
		}
		s.Active = s.Unlocked && s.On
		out = append(out, s)
	}
	return out
}

// owns is the scope a buy row is bought at for hero (ScopeHero, ScopeAccount) or "".
func (g *Gate) owns(id, hero string) string {
	if g.Bought != nil {
		if g.Bought(id) {
			return ScopeHero
		}
		return ""
	}
	if g.Buys == nil {
		return ""
	}
	switch g.Buys.Owned(id, hero) {
	case "account":
		return ScopeAccount
	case "hero":
		return ScopeHero
	}
	return ""
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Knobs is the union of the knobs of every active automation (nil when none is).
func (g *Gate) Knobs() map[string]float64 {
	var m map[string]float64
	for _, s := range g.Statuses() {
		if !s.Active {
			continue
		}
		a, _ := g.Cat.Find(s.ID)
		if m == nil {
			m = map[string]float64{}
		}
		for k, v := range a.Knobs {
			m[k] = v
		}
	}
	return m
}

// Signature is a short string that changes when the set of active automations changes.
func (g *Gate) Signature() string {
	sig := ""
	for _, s := range g.Statuses() {
		if s.Active {
			sig += s.ID + ","
		}
	}
	return sig
}

// SetSwitch turns an unlocked automation on or off for this hero. A locked or unknown one is refused with ok false.
func (g *Gate) SetSwitch(id string, on bool) (ok bool, err error) {
	var st *Status
	for _, s := range g.Statuses() {
		if s.ID == id {
			s := s
			st = &s
		}
	}
	if st == nil || !st.Unlocked || g.file == nil {
		return false, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	var next []string
	for id2 := range g.off() {
		if id2 != id {
			next = append(next, id2)
		}
	}
	if !on {
		next = append(next, id)
	}
	return true, g.file.Save(switches{Off: next})
}

// Observe records every catalog feat the hero has, read through r (the live quest words or the save). A feat counts only on
// EvSave or EvMemory evidence, never a proxy. It returns the feats newly written to the ledger.
func (g *Gate) Observe(r quest.Reader, hardcore bool, now time.Time) ([]Feat, error) {
	hero := ""
	if g.Hero != nil {
		hero = g.Hero()
	}
	return g.ObserveAs(hero, r, hardcore, now)
}

// ObserveAs is Observe for a named hero (the save scan records every character of the account, not only the one in play).
func (g *Gate) ObserveAs(hero string, r quest.Reader, hardcore bool, now time.Time) ([]Feat, error) {
	if hero == "" || g.Ledger == nil || g.Dev {
		return nil, nil
	}
	var added []Feat
	for _, f := range g.feats() {
		st, err := quest.BossDead(r, f.Boss, f.Difficulty)
		if err != nil {
			return added, err
		}
		if !st.Dead || st.Evidence < quest.EvSave {
			continue
		}
		wrote, err := g.Ledger.Record(hero, f, hardcore, now)
		if err != nil {
			return added, err
		}
		if wrote {
			added = append(added, f)
		}
	}
	return added, nil
}

// feats is every feat to keep in the ledger: the catalog's, then the extras whose boss has a kill word, without repeats.
func (g *Gate) feats() []Feat {
	out := g.Cat.Feats()
	have := map[string]bool{}
	for _, f := range out {
		have[f.Key()] = true
	}
	for _, f := range g.ExtraFeats {
		if !have[f.Key()] && f.Kind == "boss_killed" && quest.BossQuest(f.Boss) != "" {
			have[f.Key()] = true
			out = append(out, f)
		}
	}
	return out
}

// HasFeat says whether the current hero holds the feat itself or the account holds it (Need heroes' points). It reads the
// ledger, never the game.
func (g *Gate) HasFeat(f Feat) bool {
	if g.Ledger == nil {
		return false
	}
	entries, _ := g.Ledger.Entries()
	hero := ""
	if g.Hero != nil {
		hero = g.Hero()
	}
	return hero != "" && contains(Heroes(entries, f), hero) || Points(entries, f, g.Cat.HardcoreWeight) >= g.Cat.AccountHeroes
}
