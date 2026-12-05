package hero

import (
	"strings"

	"d2lod-bot/internal/data"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/points"
)

// DBTables answers Tables from the game's tables.
func DBTables(db *data.DB) Tables { return dbTables{db} }

type dbTables struct{ db *data.DB }

func (t dbTables) SkillID(name string) (int, bool) {
	s := t.db.SkillByName(name)
	if s == nil {
		return 0, false
	}
	return s.ID, true
}

func (t dbTables) SkillIndex(class string, id int) (int, bool) {
	pt := points.Tables{Skills: t.db.Skills, Classes: t.db.Classes}
	c := pt.Class(class)
	if c == nil {
		return 0, false
	}
	return points.ClassSkillIndex(pt, c.Code, id)
}

func (t dbTables) Req(name string) []string { return leveler.DBReq(t.db)(name) }

func (t dbTables) Rule(class string) leveler.Rule {
	return leveler.DBRule(t.db, leveler.ClassCode(t.db, class))
}

// StarterWeapon is the first charstats starting item worn in the right arm (U: the location column value "rarm" is
// the 1.14d charstats.txt one; not read back from a live table here).
func (t dbTables) StarterWeapon(class string) string {
	c := t.db.ClassByName(class)
	if c == nil {
		return ""
	}
	for _, it := range c.Items {
		if strings.EqualFold(it.Location, "rarm") {
			return it.Code
		}
	}
	return ""
}

// Gainer is the optional half of Tables that knows the class's per-level gains (charstats.txt, quarter points).
// A raw level write (`debug stat 12`) does not grant them (V frames of the clips: max mana 15 at clvl 14 to 20).
type Gainer interface {
	// ManaPerLevel is the class's mana gain per level in quarter points (4 = 1 per level); ok is false for an unknown class.
	ManaPerLevel(class string) (quarter int, ok bool)
	// LifePerLevel is the same for life (charstats LifePerLevel).
	LifePerLevel(class string) (quarter int, ok bool)
}

func (t dbTables) ManaPerLevel(class string) (int, bool) {
	c := t.db.ClassByName(class)
	if c == nil {
		return 0, false
	}
	return c.ManaPerLevel, true
}

func (t dbTables) LifePerLevel(class string) (int, bool) {
	c := t.db.ClassByName(class)
	if c == nil {
		return 0, false
	}
	return c.LifePerLevel, true
}

// LevelMana is the mana a played hero of the level has above the level-1 maximum: (level-1) x the class gain, in
// quarter points divided by 4 and rounded down (the game keeps the fraction; the lab verb takes whole points).
func LevelMana(level, quarterPerLevel int) int { return LevelGain(level, quarterPerLevel) }

// LevelGain is the same arithmetic for any per-level stat: (level-1) x quarter points / 4.
func LevelGain(level, quarterPerLevel int) int {
	if level < 2 || quarterPerLevel <= 0 {
		return 0
	}
	return (level - 1) * quarterPerLevel / 4
}
