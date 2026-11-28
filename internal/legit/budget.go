package legit

import (
	"fmt"
	"strings"
)

// Quests are the reward quest ids (QuestFacts ids) taken in normal, nightmare and hell.
type Quests [3][]string

// BudgetIn is what a budget is computed for. Difficulty is the difficulty the hero is in (0 normal to 2 hell).
type BudgetIn struct {
	Class      string
	Level      int
	Quests     Quests
	Difficulty int
}

// SkillRule is what one class skill allows at the level.
type SkillRule struct {
	ID        int
	Key       string
	MaxLevel  int      // hard points (skills.txt maxlvl; 0 = no cap in the table)
	ReqLevel  int      // the first point needs this character level
	ReqSkills []string // each needs a hard point first
	Open      bool     // ReqLevel <= Level
}

// Allowance is what a hero of the class, level and quests may hold.
type Allowance struct {
	Class       string
	Level       int
	BaseStats   [4]int // strength, energy, dexterity, vitality at level 1 (charstats)
	StatPoints  int    // stat points above the base: StatPerLevel x (level-1) + quest stat points
	SkillPoints int    // (level-1) + quest skill points
	BookPoints  int    // of SkillPoints, those paid only when a Book of Skill is read
	LifeBonus   int    // Potion of Life
	ExpMin      int64  // experience the level needs
	ExpMax      int64  // last experience value of the level; -1 at the maximum level
	PurseCap    int
	StashCap    int
	RiteOpen    bool // the Ancients accept the level in Difficulty
	Skills      []SkillRule
}

// Budget computes the allowance from the tables and the verified constants. An unknown class, a level out of the
// experience table's range or an unknown quest id is an error that names it (no fallback class).
func Budget(t Tables, in BudgetIn) (Allowance, error) {
	c, err := t.classByName(in.Class)
	if err != nil {
		return Allowance{}, err
	}
	if t.Exp == nil {
		return Allowance{}, fmt.Errorf("legit: no experience table")
	}
	if in.Level < 1 || in.Level > t.Exp.MaxLevel {
		return Allowance{}, fmt.Errorf("legit: level %d outside 1-%d (experience table)", in.Level, t.Exp.MaxLevel)
	}
	if in.Difficulty < 0 || in.Difficulty > 2 {
		return Allowance{}, fmt.Errorf("legit: difficulty %d outside 0-2", in.Difficulty)
	}
	if c.StatPerLevel <= 0 {
		return Allowance{}, fmt.Errorf("legit: class %s has no StatPerLevel in charstats", c.Name)
	}
	a := Allowance{
		Class: c.Name, Level: in.Level,
		BaseStats:   [4]int{c.Str, c.Int, c.Dex, c.Vit},
		StatPoints:  c.StatPerLevel * (in.Level - 1),
		SkillPoints: SkillPerLevel * (in.Level - 1),
		ExpMin:      t.Exp.ToReach(in.Level), ExpMax: -1,
		PurseCap: PursePerLevel * in.Level, StashCap: StashCap,
		RiteOpen: in.Level >= RiteLevel[in.Difficulty],
	}
	if in.Level < t.Exp.MaxLevel {
		a.ExpMax = t.Exp.ToReach(in.Level+1) - 1
	}
	for d, ids := range in.Quests {
		seen := map[string]bool{}
		for _, id := range ids {
			q, ok := questFact(id)
			if !ok {
				return Allowance{}, fmt.Errorf("legit: unknown quest %q (data/legit/facts.json ids)", id)
			}
			if seen[id] {
				return Allowance{}, fmt.Errorf("legit: quest %q twice in difficulty %d", id, d)
			}
			seen[id] = true
			a.StatPoints += q.StatPoints
			a.SkillPoints += q.SkillPoints
			a.LifeBonus += q.Life
			if q.Book {
				a.BookPoints += q.SkillPoints
			}
		}
	}
	skills := t.classSkills(c.Code)
	if len(skills) == 0 {
		return Allowance{}, fmt.Errorf("legit: class %s (code %q) has no skills in the skills table", c.Name, c.Code)
	}
	for _, s := range skills {
		r := SkillRule{ID: s.ID, Key: s.Key, MaxLevel: s.MaxLevel, ReqLevel: s.ReqLevel, Open: s.ReqLevel <= in.Level}
		for _, k := range s.ReqSkills {
			if strings.TrimSpace(k) != "" {
				r.ReqSkills = append(r.ReqSkills, k)
			}
		}
		a.Skills = append(a.Skills, r)
	}
	return a, nil
}
