package bot

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"d2lod-bot/internal/d2"
)

// Shrines and wells met on a walk (card shrinewell; idea from the Kolbot shriner, table and rule ours). This file is the
// decision only: given what the hero needs, is the shrine or well worth the detour. The rule table is data
// (shrinerules.json). A row names a kind and the need that makes it worth taking: life below Life percent, mana below
// Mana percent (only for a class that spends mana, d2.ClassTraits.ManaNeed), or an experience bonus that is not already
// running. Nothing is taken while a boss is near. UNVERIFIED: the game ids of the kinds (kind names are ours; the lab
// read that counts shrines per game and maps objects.txt ids to kinds is still to do), so the walk does not call this yet.

//go:embed shrinerules.json
var shrineRulesJSON []byte

// ShrineRule is one row of the table.
type ShrineRule struct {
	Kind     string `json:"kind"`
	Life     int    `json:"life,omitempty"`     // take when life is below this percent (0: not a life shrine)
	Mana     int    `json:"mana,omitempty"`     // take when mana is below this percent (0: not a mana shrine)
	XP       bool   `json:"xp,omitempty"`       // an experience bonus: take when none runs
	NeedMana bool   `json:"needMana,omitempty"` // the mana part counts only for a class with ManaNeed above 0
}

// ShrineNeed is what the hero needs now.
type ShrineNeed struct {
	Class       d2.Class
	LifePct     int
	ManaPct     int
	XPBuffLeftS int // seconds an experience bonus still runs (0: none)
	BossNear    bool
}

// xpBuffMinLeftS: an experience shrine is not taken while the bonus still has more than this many seconds (Kolbot: 30).
const xpBuffMinLeftS = 30

type shrineTable struct {
	Rules []ShrineRule `json:"rules"`
}

func loadShrineRules() ([]ShrineRule, error) {
	var t shrineTable
	if err := json.Unmarshal(shrineRulesJSON, &t); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, r := range t.Rules {
		if r.Kind == "" || seen[r.Kind] || (r.Life == 0 && r.Mana == 0 && !r.XP) {
			return nil, fmt.Errorf("bot: shrine rule %q missing, twice or without a need", r.Kind)
		}
		seen[r.Kind] = true
	}
	return t.Rules, nil
}

// ShrineWanted says whether the kind is worth taking now. An unknown kind or an unknown class is an error naming it.
func ShrineWanted(kind string, n ShrineNeed) (bool, error) {
	rules, err := loadShrineRules()
	if err != nil {
		return false, err
	}
	traits, err := d2.TraitsOf(n.Class)
	if err != nil {
		return false, err
	}
	for _, r := range rules {
		if r.Kind != kind {
			continue
		}
		if n.BossNear {
			return false, nil
		}
		switch {
		case r.Life > 0 && n.LifePct < r.Life:
			return true, nil
		case r.Mana > 0 && n.ManaPct < r.Mana && (!r.NeedMana || traits.ManaNeed > 0):
			return true, nil
		case r.XP && n.XPBuffLeftS <= xpBuffMinLeftS:
			return true, nil
		}
		return false, nil
	}
	return false, fmt.Errorf("bot: unknown shrine kind %q", kind)
}
