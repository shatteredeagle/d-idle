package legit

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/cheat/d2s"
)

var diffNames = [3]string{"normal", "nightmare", "hell"}

// questsWhere lists, per difficulty, the reward quests whose word passes keep.
func questsWhere(h Hero, keep func(w uint16) bool) Quests {
	var q Quests
	for d := 0; d < 3; d++ {
		for _, f := range questFacts {
			if keep(h.Quests[d][f.Word]) {
				q[d] = append(q[d], f.ID)
			}
		}
	}
	return q
}

// questsBit0 is the reward-bit reading: a quest counts when bit 0 of its word is set, except a BitU quest, whose
// bit 0 is not trusted: it counts when its word is non-zero iff widen, and never otherwise.
func questsBit0(h Hero, widen bool) Quests {
	var q Quests
	for d := 0; d < 3; d++ {
		for _, f := range questFacts {
			w := h.Quests[d][f.Word]
			if (f.BitU && widen && w != 0) || (!f.BitU && w&1 != 0) {
				q[d] = append(q[d], f.ID)
			}
		}
	}
	return q
}

func activeDifficulty(h Hero) int {
	for d := 2; d >= 0; d-- {
		if h.Active[d]&0x80 != 0 {
			return d
		}
	}
	return 0
}

// Validate runs every Phase 1 rule on the hero. The quest-reward budgets have two readings: the impossible test
// counts every quest whose word is non-zero (the most generous reading; the reward bit is U), the bit-0 reading only
// yields Suspicious or Info.
func Validate(t Tables, h Hero) Report {
	var r Report
	add := func(rule string, sev Severity, status, format string, a ...any) {
		r.Findings = append(r.Findings, Finding{Rule: rule, Severity: sev, Status: status, Msg: fmt.Sprintf(format, a...)})
	}
	ran := func(rule string) { r.Ran = append(r.Ran, rule) }
	// fail emits Impossible for a V rule and Unchecked for an S or U one.
	fail := func(rule, status, format string, a ...any) {
		if status == "V" {
			add(rule, Impossible, status, format, a...)
			return
		}
		add(rule, Unchecked, status, "failed, rule unverified: "+format, a...)
	}

	// H2: only expansion, softcore, non-ladder heroes of a class in the tables are judged.
	ran("H2")
	c, err := t.class(h.ClassID)
	if err != nil {
		add("H2", Unsupported, "V", "%v", err)
		return r
	}
	r.Class, r.Level = c.Name, h.Level
	switch {
	case h.Flags&d2s.FlagHardcore != 0:
		add("H2", Unsupported, "V", "hardcore hero: not judged by softcore rules")
	case h.Flags&d2s.FlagExpansion == 0:
		add("H2", Unsupported, "V", "classic (non-expansion) hero: out of scope")
	case h.Flags&d2s.FlagLadder != 0:
		add("H2", Unsupported, "V", "ladder hero: out of scope")
	}
	if r.Count(Unsupported) > 0 {
		return r
	}

	ran("H3")
	if h.HeaderLevel != h.Level {
		fail("H3", "S", "header level %d differs from the level stat %d", h.HeaderLevel, h.Level)
	}

	diff := activeDifficulty(h)
	wide, err := Budget(t, BudgetIn{Class: c.Name, Level: h.Level, Quests: questsWhere(h, func(w uint16) bool { return w != 0 }), Difficulty: diff})
	if err != nil {
		add("H4", Unchecked, "V", "no budget: %v", err)
		return r
	}
	bit0, _ := Budget(t, BudgetIn{Class: c.Name, Level: h.Level, Quests: questsBit0(h, false), Difficulty: diff})
	bit0hi, _ := Budget(t, BudgetIn{Class: c.Name, Level: h.Level, Quests: questsBit0(h, true), Difficulty: diff})

	// H4: experience fits the level (table V; the fork levels up as soon as the experience reaches the next row).
	ran("H4")
	if int64(h.Exp) < wide.ExpMin || (wide.ExpMax >= 0 && int64(h.Exp) > wide.ExpMax) {
		hi := "max level"
		if wide.ExpMax >= 0 {
			hi = fmt.Sprint(wide.ExpMax)
		}
		fail("H4", "V", "%s level %d holds %d experience; the experience table allows %d to %s", c.Name, h.Level, h.Exp, wide.ExpMin, hi)
	}

	// P1, P2: stat budget and class bases (V: points come only from level-ups and Lam Esen; a respec keeps the
	// total and restores the bases).
	ran("P1")
	ran("P2")
	names := [4]string{"strength", "energy", "dexterity", "vitality"}
	total, base := h.UnspentStat, 0
	for i, v := range h.Stats {
		total += v
		base += wide.BaseStats[i]
		if v < wide.BaseStats[i] {
			fail("P2", "V", "%s %d is under the %s base %d (charstats)", names[i], v, c.Name, wide.BaseStats[i])
		}
	}
	levelStats := base + wide.StatPoints - 5*len(flatten(questsWhere(h, func(w uint16) bool { return w != 0 }), "lam_esen"))
	switch {
	case total > base+wide.StatPoints:
		fail("P1", "V", "%d stat points (spent and unspent, bases included) above the %s level %d maximum %d", total, c.Name, h.Level, base+wide.StatPoints)
	case total < levelStats:
		fail("P1", "V", "%d stat points below the %d that %s level %d always has", total, levelStats, c.Name, h.Level)
	case total != base+bit0.StatPoints:
		add("P1", Suspicious, "U", "%d stat points; the reward-bit reading expects %d", total, base+bit0.StatPoints)
	}

	// P3: skill budget.
	ran("P3")
	spent := 0
	for _, b := range h.SkillBlock {
		spent += int(b)
	}
	skills := spent + h.UnspentSkill
	switch {
	case skills > wide.SkillPoints:
		fail("P3", "V", "%d skill points (%d spent, %d unspent) above the %s level %d maximum %d with the quests touched", skills, spent, h.UnspentSkill, c.Name, h.Level, wide.SkillPoints)
	case skills < SkillPerLevel*(h.Level-1):
		fail("P3", "V", "%d skill points below the %d that level %d always has", skills, SkillPerLevel*(h.Level-1), h.Level)
	case skills > bit0hi.SkillPoints || skills < bit0.SkillPoints-bit0.BookPoints:
		add("P3", Suspicious, "U", "%d skill points; the reward-bit reading expects %d to %d (%d of them from a book)", skills, bit0.SkillPoints, bit0hi.SkillPoints, bit0.BookPoints)
	case skills < bit0.SkillPoints:
		add("P3", Info, "V", "%d skill point(s) short: a Book of Skill not read yet", bit0.SkillPoints-skills)
	}

	// P4: per skill: max level, required level, prerequisites (the tests of skilltree.CanAdd on the end state).
	ran("P4")
	if len(wide.Skills) != len(h.SkillBlock) {
		add("P4", Unchecked, "V", "class %s has %d skills in the table, the save block has %d", c.Name, len(wide.Skills), len(h.SkillBlock))
	} else {
		byKey := map[string]int{}
		for i, s := range wide.Skills {
			byKey[strings.ToLower(s.Key)] = i
		}
		for i, s := range wide.Skills {
			pts := int(h.SkillBlock[i])
			if pts == 0 {
				continue
			}
			if s.MaxLevel > 0 && pts > s.MaxLevel {
				fail("P4", "V", "%s has %d hard points, maxlvl %d", s.Key, pts, s.MaxLevel)
			}
			if !s.Open {
				fail("P4", "V", "%s has points at level %d, reqlevel %d", s.Key, h.Level, s.ReqLevel)
			}
			for _, req := range s.ReqSkills {
				j, ok := byKey[strings.ToLower(req)]
				if !ok {
					add("P4", Unchecked, "V", "%s needs %q, not a %s skill in the table", s.Key, req, c.Name)
					continue
				}
				if h.SkillBlock[j] == 0 {
					fail("P4", "V", "%s has %d points but its prerequisite %s has none", s.Key, pts, req)
				}
			}
		}
	}

	// G1: gold caps.
	ran("G1")
	if h.Gold > wide.PurseCap {
		fail("G1", "V", "purse %d above the level %d cap %d", h.Gold, h.Level, wide.PurseCap)
	}
	if h.Stash > wide.StashCap {
		fail("G1", "V", "stash gold %d above the cap %d", h.Stash, wide.StashCap)
	}

	// Q1, Q2, Q3: act, difficulty, waypoint and Rite consistency. Act and difficulty access is game knowledge (S)
	// read from non-zero quest words; the Rite gate is V but its done bit is U.
	ran("Q1")
	ran("Q2")
	ran("Q3")
	for d := 0; d < 3; d++ {
		open := 1
		for open < 5 && (h.Quests[d][actBoss[open-1][0]] != 0 || h.Quests[d][actBoss[open-1][1]] != 0) {
			open++
		}
		if act := int(h.Active[d]&7) + 1; act > open && (d == diff || h.Active[d]&7 != 0) {
			fail("Q1", "S", "%s: active act %d but the quests open act %d at most", diffNames[d], act, open)
		}
		if d > 0 && (d == diff || anyWord(h.Quests[d])) && h.Quests[d-1][eveWord] == 0 {
			fail("Q1", "S", "%s in use but %s Eve of Destruction untouched", diffNames[d], diffNames[d-1])
		}
		for bit := 0; bit < 39; bit++ {
			if h.Waypoints[d]>>uint(bit)&1 == 1 && waypointAct(bit) > open {
				fail("Q2", "S", "%s: waypoint bit %d (act %d) active but the quests open act %d at most", diffNames[d], bit, waypointAct(bit), open)
			}
		}
		if h.Quests[d][riteWord]&1 != 0 && h.Level < RiteLevel[d] {
			fail("Q3", "U", "%s Rite of Passage done at level %d, the Ancients need %d", diffNames[d], h.Level, RiteLevel[d])
		}
	}
	return r
}

func flatten(q Quests, id string) []string {
	var out []string
	for _, ids := range q {
		for _, x := range ids {
			if x == id {
				out = append(out, x)
			}
		}
	}
	return out
}

func anyWord(w [48]uint16) bool {
	for _, v := range w {
		if v != 0 {
			return true
		}
	}
	return false
}

// ValidateSave decodes and validates a .d2s.
func ValidateSave(t Tables, b []byte) (Report, error) {
	h, err := FromSave(b)
	if err != nil {
		return Report{}, err
	}
	return Validate(t, h), nil
}
