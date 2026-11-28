// Package legit audits the end state of a hero against the game's rules: experience, stat and skill budgets,
// per-skill rules, gold caps and quest consistency (docs/legit.md, Phase 1 of
// docs/design/legit-hero-generator-2026-11-28.md). Class data comes from the extracted tables (internal/data); the
// constants no table holds are in facts.go (mirrored from data/legit/facts.json). It never writes a save and the save
// path (internal/savesafe) never calls it: legitimacy is about evidence, validity about corruption.
package legit

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/data"
)

// Severity of a finding. Only a rule with status V may emit Impossible.
type Severity string

const (
	Impossible  Severity = "impossible"  // no sequence of play reaches this state
	Suspicious  Severity = "suspicious"  // reachable, but only under a reading of the save that is U
	Unchecked   Severity = "unchecked"   // the rule could not run, or its status is S or U and it failed
	Unsupported Severity = "unsupported" // hardcore, classic, ladder or an unknown class: not judged
	Info        Severity = "info"
)

// Finding is one rule result that is not a plain pass.
type Finding struct {
	Rule     string   `json:"rule"` // H2, P3, ...
	Severity Severity `json:"severity"`
	Status   string   `json:"status"` // the rule's own status: V, S or U
	Msg      string   `json:"msg"`
}

// Tables is the narrow part of data.DB the rules read; tests build it by hand.
type Tables struct {
	Classes []*data.CharClass
	Skills  []*data.Skill
	Exp     *data.Experience
}

// TablesOf takes the tables from a loaded DB.
func TablesOf(db *data.DB) Tables { return Tables{Classes: db.Classes, Skills: db.Skills, Exp: db.Exp} }

func (t Tables) class(id int) (*data.CharClass, error) {
	for _, c := range t.Classes {
		if c.ID == id {
			return c, nil
		}
	}
	return nil, fmt.Errorf("legit: class id %d is not in the charstats table", id)
}

func (t Tables) classByName(name string) (*data.CharClass, error) {
	for _, c := range t.Classes {
		if strings.EqualFold(c.Name, name) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("legit: class %q is not in the charstats table", name)
}

// classSkills are the class's skills.txt rows in id order: the order of the 30-byte skill block of a save (S: the
// format notes; V that internal/cheat/d2s reads the block the same way for the seven classes).
func (t Tables) classSkills(code string) []*data.Skill {
	var out []*data.Skill
	for _, s := range t.Skills {
		if s.Class == code {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Stat ids of the character block (V: internal/cheat/d2s decodes them).
const (
	statStr, statEne, statDex, statVit, statPts, skillPts = 0, 1, 2, 3, 4, 5
	statLevel, statExp, statGold, statStash               = 12, 13, 14, 15
)

// Hero is the decoded end state the rules read.
type Hero struct {
	Name         string
	ClassID      int
	HeaderLevel  int
	Level        int    // stat 12
	Exp          uint32 // stat 13
	Stats        [4]int // strength, energy, dexterity, vitality (stat ids 0 to 3)
	UnspentStat  int
	UnspentSkill int
	SkillBlock   [30]byte
	Quests       [3][48]uint16
	Waypoints    [3]uint64
	Active       [3]byte // header difficulty bytes: bit 7 last played, low 3 bits the act index
	Gold, Stash  int
	Flags        byte
}

// FromSave decodes a .d2s with the existing parser (it checks length, signature and checksum first).
func FromSave(b []byte) (Hero, error) {
	f, err := d2s.Parse(b)
	if err != nil {
		return Hero{}, err
	}
	st := func(id int) int { v, _ := f.Stat(id); return int(v) }
	h := Hero{
		Name: f.Name(), ClassID: f.Class(), HeaderLevel: f.Level(), Level: st(statLevel),
		Stats:       [4]int{st(statStr), st(statEne), st(statDex), st(statVit)},
		UnspentStat: st(statPts), UnspentSkill: st(skillPts),
		SkillBlock: f.SkillBlock(), Gold: st(statGold), Stash: st(statStash), Flags: f.Status(),
	}
	exp, _ := f.Stat(statExp)
	h.Exp = exp
	for d := 0; d < 3; d++ {
		for i := 0; i < 48; i++ {
			h.Quests[d][i], _ = f.QuestWord(d, i)
		}
		h.Waypoints[d] = f.WaypointMask(d)
		h.Active[d] = f.Difficulty(d)
	}
	return h, nil
}

// Report is the result of Validate.
type Report struct {
	Class    string    `json:"class"`
	Level    int       `json:"level"`
	Ran      []string  `json:"ran"` // rules that ran
	Findings []Finding `json:"findings"`
}

// Count returns the number of findings of severity s.
func (r Report) Count(s Severity) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == s {
			n++
		}
	}
	return n
}

// Has reports whether rule id produced a finding of severity s.
func (r Report) Has(rule string, s Severity) bool {
	for _, f := range r.Findings {
		if f.Rule == rule && f.Severity == s {
			return true
		}
	}
	return false
}

// Summary is one line: the verdict and the counts.
func (r Report) Summary() string {
	verdict := "clean"
	switch {
	case r.Count(Unsupported) > 0:
		verdict = "unsupported"
	case r.Count(Impossible) > 0:
		verdict = "IMPOSSIBLE"
	}
	return fmt.Sprintf("legit: %s (%s level %d; rules v%d; %d impossible, %d suspicious, %d unchecked, %d info)", verdict,
		r.Class, r.Level, RulesVersion, r.Count(Impossible), r.Count(Suspicious), r.Count(Unchecked), r.Count(Info))
}

// RulesVersion is bumped when any rule or its status changes.
const RulesVersion = 1
