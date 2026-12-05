// Package gearscore scores one piece of gear for one hero: a weighted sum whose resist part counts only up to the
// resist cap, measured against what the hero has WITHOUT the piece it replaces (idea from the SoloLeveling and Koolo
// reads, docs/research/sololeveling-deep-read-2026-12-05.md; the code and weights here are our own). Pure and
// inert: nothing in the bot calls it yet. Equipping stays an unlock (docs/gear-policy.md); the first consumer is to be
// an advisor or log line. Weights are data (weights.json, all U).
package gearscore

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"d2lod-bot/internal/d2"
)

//go:embed weights.json
var weightsJSON []byte

// Role weights: one row per role (caster, melee, merc), classes map to a role.
type Role struct {
	Life, Mana, Defense, Damage float64
	BeltColumn                  float64
	Resist                      map[string]float64
}

// Weights is the parsed weights.json.
type Weights struct {
	Classes map[string]string
	Roles   map[string]Role
}

var (
	once sync.Once
	def  *Weights
	derr error
)

// Default returns the embedded weights.
func Default() (*Weights, error) {
	once.Do(func() {
		def = &Weights{}
		if derr = json.Unmarshal(weightsJSON, def); derr != nil {
			return
		}
		for c, r := range def.Classes {
			if _, ok := def.Roles[r]; !ok {
				derr = fmt.Errorf("gearscore: class %q has unknown role %q", c, r)
			}
		}
	})
	return def, derr
}

// Resist order of the arrays below.
const (
	Fire = iota
	Cold
	Lightning
	Poison
)

var resistNames = [4]string{"fire", "cold", "lightning", "poison"}

// Slot names accepted by Score.
var slots = map[string]bool{"head": true, "body": true, "weapon": true, "shield": true, "gloves": true,
	"belt": true, "boots": true, "amulet": true, "ring": true}

// Item is what the scorer reads of a piece. Zero means absent.
type Item struct {
	Slot        string
	Life, Mana  int
	Defense     int
	AvgDamage   float64 // weapons: average of min and max, or damage per second if the caller has it
	Resist      [4]int  // fire, cold, lightning, poison (raw item values)
	BeltColumns int     // belts: potion columns (4 slots each)
	ReqLvl      int
	ReqStr      int
	ReqDex      int
	Sockets     int  // not scored: what goes in them is unknown
	Runeword    bool // not scored: the stat list is not read
}

// Hero is the wearer. Resist is the raw total of all worn gear (no difficulty penalty); MaxResBonus is stat 0x26.
type Hero struct {
	Class       string // a name or code ("Sorceress", "sor"); unknown errors
	Role        string // optional override, e.g. "merc"
	Level       int
	Str, Dex    int
	Difficulty  int // 0 Normal, 1 Nightmare, 2 Hell
	Resist      [4]int
	MaxResBonus int
}

// Result is the score and the reasons that moved it.
type Result struct {
	Score float64
	Notes []string
}

func (w *Weights) role(h Hero) (Role, error) {
	name := h.Role
	if name == "" {
		var ok bool
		if name, ok = w.Classes[ClassOf(h)]; !ok {
			return Role{}, fmt.Errorf("gearscore: unknown class %q", h.Class)
		}
	}
	r, ok := w.Roles[name]
	if !ok {
		return Role{}, fmt.Errorf("gearscore: unknown role %q", name)
	}
	return r, nil
}

// Score is the worth of it worn by h in place of replaced (nil: the slot is empty). The resist part is the capped
// climb from the hero's total minus the replaced piece; everything else is the piece's own value, so Score(a) and
// Score(b) for the same hero and slot compare directly. A piece the hero cannot wear scores 0.
func (w *Weights) Score(it Item, h Hero, replaced *Item) (Result, error) {
	role, err := w.role(h)
	if err != nil {
		return Result{}, err
	}
	if !slots[it.Slot] {
		return Result{}, fmt.Errorf("gearscore: unknown slot %q", it.Slot)
	}
	var r Result
	if it.ReqLvl > h.Level || it.ReqStr > h.Str || it.ReqDex > h.Dex {
		r.Notes = append(r.Notes, fmt.Sprintf("cannot wear: needs level %d str %d dex %d, hero has %d/%d/%d",
			it.ReqLvl, it.ReqStr, it.ReqDex, h.Level, h.Str, h.Dex))
		return r, nil
	}
	if it.Runeword {
		r.Notes = append(r.Notes, "runeword stats unknown: not scored")
	}
	if it.Sockets > 0 {
		r.Notes = append(r.Notes, "sockets unknown: not scored")
	}
	r.Score = role.Life*float64(it.Life) + role.Mana*float64(it.Mana) + role.Defense*float64(it.Defense)
	if it.Slot == "weapon" {
		r.Score += role.Damage * it.AvgDamage
	}
	if it.Slot == "belt" {
		r.Score += role.BeltColumn * float64(it.BeltColumns)
	}
	// Resists count to the raw total that reaches the cap: cap minus the (negative) difficulty penalty.
	capRaw := d2.ResistTable.BaseCap + h.MaxResBonus - d2.Difficulty(h.Difficulty).ResistPenalty()
	for i, n := range resistNames {
		rest := h.Resist[i]
		if replaced != nil {
			rest -= replaced.Resist[i]
		}
		r.Score += role.Resist[n] * float64(min(rest+it.Resist[i], capRaw)-min(rest, capRaw))
	}
	return r, nil
}

// Gain is Score(it) minus Score(replaced) for the same hero: positive means the swap is an upgrade.
func (w *Weights) Gain(it Item, h Hero, replaced Item) (float64, error) {
	a, err := w.Score(it, h, &replaced)
	if err != nil {
		return 0, err
	}
	b, err := w.Score(replaced, h, &replaced)
	if err != nil {
		return 0, err
	}
	return a.Score - b.Score, nil
}

// ClassOf is the lowercase three letter code of the hero's class (test helper and caller convenience).
func ClassOf(h Hero) string {
	c := strings.ToLower(strings.TrimSpace(h.Class))
	if len(c) > 3 {
		c = c[:3]
	}
	return c
}
