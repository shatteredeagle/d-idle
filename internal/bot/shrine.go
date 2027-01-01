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
// running. Nothing is taken while a boss is near. The walk calls shrineStep (below, card wiring): objects.txt names the
// kind of a well and of the fixed health and mana shrines, the random "Shrine" rows are not taken (their type is not in
// the object row). UNVERIFIED: the lab count of shrines per game (the `shrine seen` and `shrine used` log lines).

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
	Level       int // character level, for a class whose mana use starts at manaFromClvl
	XPBuffLeftS int // seconds an experience bonus still runs (0: none)
	BossNear    bool
}

// xpBuffMinLeftS: an experience shrine is not taken while the bonus still has more than this many seconds (Kolbot: 30).
const xpBuffMinLeftS = 30

type shrineTable struct {
	Rules []ShrineRule `json:"rules"`
	// Reach is how far (subtiles) a shrine or well is walked to; KindsByObjectName maps the lower-case objects.txt name
	// to the rule kinds it can serve (a well restores life and mana: both kinds).
	Reach             int                 `json:"reach"`
	KindsByObjectName map[string][]string `json:"kindsByObjectName"`
}

func loadShrineRules() ([]ShrineRule, error) {
	t, err := loadShrineTable()
	if err != nil {
		return nil, err
	}
	return t.Rules, nil
}

func loadShrineTable() (*shrineTable, error) {
	var t shrineTable
	if err := json.Unmarshal(shrineRulesJSON, &t); err != nil {
		return nil, err
	}
	if t.Reach <= 0 {
		return nil, fmt.Errorf("bot: shrine table needs a reach")
	}
	seen := map[string]bool{}
	for _, r := range t.Rules {
		if r.Kind == "" || seen[r.Kind] || (r.Life == 0 && r.Mana == 0 && !r.XP) {
			return nil, fmt.Errorf("bot: shrine rule %q missing, twice or without a need", r.Kind)
		}
		seen[r.Kind] = true
	}
	for name, kinds := range t.KindsByObjectName {
		for _, k := range kinds {
			if !seen[k] {
				return nil, fmt.Errorf("bot: shrine object %q names unknown kind %q", name, k)
			}
		}
	}
	return &t, nil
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
		case r.Mana > 0 && n.ManaPct < r.Mana && (!r.NeedMana || traits.ManaNeed > 0 && n.Level >= traits.ManaFromClvl):
			return true, nil
		case r.XP && n.XPBuffLeftS <= xpBuffMinLeftS:
			return true, nil
		}
		return false, nil
	}
	return false, fmt.Errorf("bot: unknown shrine kind %q", kind)
}
