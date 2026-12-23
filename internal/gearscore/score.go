// Package gearscore scores one piece of gear for one hero with SoloLeveling's tier formula (Kolbot-SoloPlay
// DynamicTiers.js tierscore: general + resist + build + skills, ideas and data facts only, never its code; every
// number and its source line is in SOURCES.md). The resist part counts only up to the resist cap, measured against
// what the hero has WITHOUT the piece it replaces (cap per difficulty, ours; SoloLeveling uses 175 for all). The
// per-class difference in SoloLeveling is the build's caster flag plus Assassin's FCR/IAS override; weights are
// data (weights.json), selected per class or per build id. Equipping stays gated by the earned auto_equip unlock
// (docs/gear-policy.md); the consumer is internal/leveler/gearscore.go behind the leveler.gearScore knob.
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

// Role is one resolved weight row (a class and caster flag, or the merc).
type Role struct {
	Life, Mana, Defense, Damage float64 // Damage weighs Item.AvgDamage (weapon base, min+max weights summed)
	BeltColumn                  float64
	Resist                      map[string]float64

	Str, Dex, MagicFind, FHR, FRW, Block, Socket float64
	CBF                                          float64 // cannot be frozen, when the hero lacks it
	FCR, IAS, HPRegen, ManaRegen                 float64
	MinDmg, MaxDmg, EleDmg, AttackRating         float64
	CrushingBlow, OpenWounds, DeadlyStrike       float64
	DmgToUndead, DmgToDemons                     float64
	LifeLeech, ManaLeech                         float64
	Absorb, DmgReduction, DmgResistPct           float64
	MagicReduction, MagicResistPct               float64
	AllSkills, ClassSkills, TabSkills, KeySkills float64
	MeleeWeaponDivisor                           float64
}

type buildRow struct {
	Class  string `json:"class"`
	Caster bool   `json:"caster"`
}

type rawWeights struct {
	General map[string]float64            `json:"general"`
	Resist  map[string]float64            `json:"resist"`
	Skills  map[string]float64            `json:"skills"`
	Build   map[string]map[string]float64 `json:"build"`
	// ClassBuild overrides single build weights per class and caster flag (Assassin FCR and IAS).
	ClassBuild map[string]map[string]map[string]float64 `json:"classBuild"`
	Classes    map[string]string                        `json:"classes"`
	Builds     map[string]buildRow                      `json:"builds"`
	Merc       struct {
		Life, Mana, Defense, Damage, BeltColumn float64
		Resist                                  map[string]float64
	} `json:"merc"`
}

// Weights is the parsed weights.json: the default build id per class, the known builds, and the resolved rows.
type Weights struct {
	Classes map[string]string   // class code -> default build id
	Builds  map[string]buildRow // build id -> class code and caster flag
	Roles   map[string]Role     // "<class>/caster", "<class>/melee" and "merc"
}

var (
	once sync.Once
	def  *Weights
	derr error
)

// Default returns the embedded weights.
func Default() (*Weights, error) {
	once.Do(func() { def, derr = parse(weightsJSON) })
	return def, derr
}

func parse(b []byte) (*Weights, error) {
	var r rawWeights
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	w := &Weights{Classes: r.Classes, Builds: r.Builds, Roles: map[string]Role{}}
	for c, id := range r.Classes {
		if bl, ok := r.Builds[id]; !ok || bl.Class != c {
			return nil, fmt.Errorf("gearscore: class %q default build %q is not a build of that class", c, id)
		}
	}
	for id, bl := range r.Builds {
		if _, ok := r.Classes[bl.Class]; !ok {
			return nil, fmt.Errorf("gearscore: build %q has unknown class %q", id, bl.Class)
		}
	}
	for c := range r.Classes {
		for _, kind := range []string{"caster", "melee"} {
			bw := map[string]float64{}
			for k, v := range r.Build[kind] {
				bw[k] = v
			}
			for k, v := range r.ClassBuild[c][kind] {
				bw[k] = v
			}
			g, rs, sk := r.General, r.Resist, r.Skills
			cbf := g["cannotBeFrozenMelee"]
			if kind == "caster" {
				cbf = g["cannotBeFrozenCaster"]
			}
			role := Role{Life: g["life"], Mana: g["mana"], Defense: g["defense"], BeltColumn: g["beltColumn"],
				Resist: map[string]float64{"fire": rs["fire"], "cold": rs["cold"], "lightning": rs["lightning"], "poison": rs["poison"]},
				Str:    g["strength"], Dex: g["dexterity"], MagicFind: g["magicFind"], FHR: g["fhr"], FRW: g["frw"],
				Block: g["block"], Socket: g["socket"], CBF: cbf,
				FCR: bw["fcr"], IAS: bw["ias"], HPRegen: bw["hpRegen"], ManaRegen: bw["manaRegen"],
				MinDmg: bw["minDmg"], MaxDmg: bw["maxDmg"], EleDmg: bw["eleDmg"], AttackRating: bw["attackRating"],
				CrushingBlow: bw["crushingBlow"], OpenWounds: bw["openWounds"], DeadlyStrike: bw["deadlyStrike"],
				DmgToUndead: bw["dmgToUndead"], DmgToDemons: bw["dmgToDemons"],
				LifeLeech: bw["lifeLeech"], ManaLeech: bw["manaLeech"],
				Absorb: rs["absorb"], DmgReduction: rs["dmgReduction"], DmgResistPct: rs["dmgResistPct"],
				MagicReduction: rs["magicReduction"], MagicResistPct: rs["magicResistPct"],
				AllSkills: sk["all"], ClassSkills: sk["class"], TabSkills: sk["tab"], KeySkills: sk["key"],
				MeleeWeaponDivisor: sk["meleeWeaponDivisor"]}
			role.Damage = role.MinDmg + role.MaxDmg
			w.Roles[c+"/"+kind] = role
		}
	}
	m := r.Merc
	w.Roles["merc"] = Role{Life: m.Life, Mana: m.Mana, Defense: m.Defense, Damage: m.Damage, BeltColumn: m.BeltColumn, Resist: m.Resist}
	return w, nil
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

// Item is what the scorer reads of a piece. Zero means absent. The stat fields are the item's own totals; the
// caller fills only what it reads (the leveler fills the base fields today, docs/gear-score-equip.md).
type Item struct {
	Slot       string
	Life, Mana int
	// Read only by the derived mana path (derive_mana.go); the default Score ignores them: energy (stat 1), per-level
	// mana (stat 217, 1/2048 per character level, SOURCES.md) and mana after each kill (stat 138).
	Energy, ManaPerLevel, ManaAfterKill int
	Defense                             int
	AvgDamage                           float64 // weapons: average of min and max base damage, or damage per second if the caller has it
	Resist                              [4]int  // fire, cold, lightning, poison (raw item values)
	BeltColumns                         int     // belts: potion columns (4 slots each)
	ReqLvl                              int
	ReqStr                              int
	ReqDex                              int
	Sockets                             int  // scored for non-runeword pieces (SoloLeveling prefers socketed bases)
	Runeword                            bool // the stat list is not read: a runeword piece is scored by its stats like any other

	AddStr, AddDex, MagicFind, FHR, FRW, Block int // stats 0, 2, 80, 99, 96, block (20 + 102)
	CannotBeFrozen                             bool
	FCR, IAS                                   int     // stats 105, 93
	HPRegen, ManaRegen                         int     // stats 74, 26
	MinDmg, MaxDmg                             int     // stats 21, 22: bonus damage on any slot (on a weapon, base included only if the caller uses it instead of AvgDamage)
	EleDmg                                     float64 // fire+cold+light+magic damage, poison already times 125/256
	AttackRating                               int
	CrushingBlow, OpenWounds, DeadlyStrike     int
	DmgToUndead, DmgToDemons                   int
	LifeLeech, ManaLeech                       int
	Absorb, DmgReduction, DmgResistPct         int // summed absorb (flat or percent), flat and percent physical reduction
	MagicReduction, MagicResistPct             int
	AllSkills, ClassSkills                     int
	TabSkills                                  int // the hero's build tab only, filtered by the caller
	KeySkills                                  int // summed levels of the build's wanted and useful skills, filtered by the caller
}

// Hero is the wearer. Resist is the raw total of all worn gear (no difficulty penalty); MaxResBonus is stat 0x26.
type Hero struct {
	Class          string // a name or code ("Sorceress", "sor"); unknown errors
	Build          string // optional plan build id (sololeveling_paladin_hammerdin); unknown or of another class errors
	Role           string // optional override, e.g. "merc"
	Level          int
	Str, Dex       int
	Difficulty     int // 0 Normal, 1 Nightmare, 2 Hell
	Resist         [4]int
	MaxResBonus    int
	CannotBeFrozen bool // the worn gear already gives it
}

// Result is the score and the reasons that moved it.
type Result struct {
	Score float64
	Notes []string
}

func (w *Weights) role(h Hero) (Role, error) {
	name := h.Role
	if name == "" {
		class := ClassOf(h)
		id, ok := w.Classes[class]
		if !ok {
			return Role{}, fmt.Errorf("gearscore: unknown class %q", h.Class)
		}
		if h.Build != "" {
			bl, ok := w.Builds[h.Build]
			if !ok {
				return Role{}, fmt.Errorf("gearscore: unknown build %q", h.Build)
			}
			if bl.Class != class {
				return Role{}, fmt.Errorf("gearscore: build %q is a %s build, hero is class %q", h.Build, bl.Class, h.Class)
			}
			id = h.Build
		}
		name = class + "/melee"
		if w.Builds[id].Caster {
			name = class + "/caster"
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
	return w.score(it, h, replaced, nil, nil, nil, nil)
}

// score is Score; a non-nil sk replaces the four skill weights (derive_skills.go) and a non-nil rt replaces the FCR and
// IAS terms (derive_rates.go); a non-nil mn replaces the max mana and mana recovery terms (derive_mana.go); a non-nil df replaces the life, defence, block, belt and resist terms (derive_defense.go).
func (w *Weights) score(it Item, h Hero, replaced *Item, sk *SkillWeights, rt *RateWeights, mn *ManaWeights, df *DefenseWeights) (Result, error) {
	role, err := w.role(h)
	if err != nil {
		return Result{}, err
	}
	if sk != nil {
		role.AllSkills, role.ClassSkills, role.TabSkills, role.KeySkills = sk.All, sk.Class, sk.Tab, sk.Key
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
		r.Notes = append(r.Notes, "runeword: scored by the stats given, base sockets not counted")
	}
	f := func(n int) float64 { return float64(n) }
	sc := 0.0
	if df == nil {
		sc = role.Life*f(it.Life) + role.Defense*f(it.Defense)
	}
	if mn != nil {
		sc += mn.Value(it)
	} else {
		sc += role.Mana * f(it.Mana)
	}
	sc += role.Str*f(it.AddStr) + role.Dex*f(it.AddDex) + role.MagicFind*f(it.MagicFind) + role.FHR*f(it.FHR) +
		role.FRW*f(it.FRW)
	if df == nil {
		sc += role.Block * f(it.Block)
	}
	if it.CannotBeFrozen && !h.CannotBeFrozen {
		sc += role.CBF
	}
	if rt != nil {
		sc += rt.Value(it.FCR, it.IAS)
	} else {
		sc += role.FCR*f(it.FCR) + role.IAS*f(it.IAS)
	}
	sc += role.HPRegen * f(it.HPRegen)
	if mn == nil {
		sc += role.ManaRegen * f(it.ManaRegen)
	}
	if !it.Runeword {
		sc += role.Socket * f(it.Sockets)
	}
	sc += role.MinDmg*f(it.MinDmg) + role.MaxDmg*f(it.MaxDmg) + role.AttackRating*f(it.AttackRating) +
		role.CrushingBlow*f(it.CrushingBlow) + role.OpenWounds*f(it.OpenWounds) + role.DeadlyStrike*f(it.DeadlyStrike) +
		role.DmgToUndead*f(it.DmgToUndead) + role.DmgToDemons*f(it.DmgToDemons) +
		role.LifeLeech*f(it.LifeLeech) + role.ManaLeech*f(it.ManaLeech)
	ele := role.EleDmg
	if it.Slot == "ring" || it.Slot == "amulet" {
		ele /= 2
	}
	sc += ele * it.EleDmg
	sc += role.Absorb*f(it.Absorb) + role.DmgReduction*f(it.DmgReduction) + role.DmgResistPct*f(it.DmgResistPct) +
		role.MagicReduction*f(it.MagicReduction) + role.MagicResistPct*f(it.MagicResistPct)
	div := 1.0
	if it.Slot == "weapon" && role.Damage > 0 && role.MeleeWeaponDivisor > 0 {
		div = role.MeleeWeaponDivisor // melee weapons count skill bonuses at a quarter
	}
	sc += (role.AllSkills*f(it.AllSkills) + role.ClassSkills*f(it.ClassSkills) + role.TabSkills*f(it.TabSkills)) / div
	sc += role.KeySkills * f(it.KeySkills)
	r.Score = sc
	if it.Slot == "weapon" {
		r.Score += role.Damage * it.AvgDamage
	}
	if df != nil {
		d, err := df.Value(h, it, replaced)
		if err != nil {
			return Result{}, err
		}
		r.Score += d
		return r, nil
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
