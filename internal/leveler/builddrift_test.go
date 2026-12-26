package leveler

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gear/geartest"
)

// BUILDDRIFT (owner direction 2026-12-07): every table of every class, levelled clvl 1 to 30 through the production
// path (HaveFor on a d2.Player with base levels and item bonuses, DBRule, Plan), stays on its rows exactly: the base
// points spent are a prefix of the table (held points aside), no point goes past the first row the game refuses, the
// stats stay within the table, the fresh table SelectBuild picks never changes, and item +skills change nothing.

// driftDB is a data.DB built from the extracted skill and class rows (gear.json, V: Patch_D2.mpq 1.14d): skills.txt
// reqlevel, reqskill1-3 and charclass, charstats StartSkill. Every class skill is on a skill page.
func driftDB(t *testing.T) *data.DB {
	t.Helper()
	sk := gearSkills(t)
	dir := t.TempDir()
	put := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var skills, desc strings.Builder
	skills.WriteString("skill\tId\tcharclass\treqlevel\tmaxlvl\treqskill1\treqskill2\treqskill3\tskilldesc\tauralencalc\n")
	desc.WriteString("skilldesc\tSkillPage\n")
	for name, s := range sk {
		req := append(append([]string{}, s.Req...), "", "", "")
		fmt.Fprintf(&skills, "%s\t%d\t%s\t%d\t20\t%s\t%s\t%s\t%s\t\n", name, s.ID, s.Class, s.ReqLevel, req[0], req[1], req[2], name)
		fmt.Fprintf(&desc, "%s\t1\n", name)
	}
	put("skills.tsv", skills.String())
	put("skilldesc.tsv", desc.String())
	var cs strings.Builder
	cs.WriteString("class\tstr\tdex\tint\tvit\tStartSkill\n")
	for _, c := range earlyClasses {
		ci, ok := gear.ClassStart(c.name)
		if !ok {
			t.Fatalf("no class row for %s", c.name)
		}
		fmt.Fprintf(&cs, "%s\t%d\t%d\t%d\t%d\t%s\n", c.cls.String(), ci.Str, ci.Dex, ci.Ene, ci.Vit, ci.Start)
	}
	put("charstats.tsv", cs.String())
	for _, n := range []string{"monstats", "levels", "experience", "itemtypes", "weapons", "armor", "misc"} {
		put(n+".tsv", "x\n")
	}
	put("stamp.json", "{}")
	put("strings.tsv", "")
	db, err := data.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

// Normal quest skill points by the clvl a played hero usually has them (data/quest-points.json: Den of Evil 1,
// Radament 1, Izual 2). U: the clvl is a typical one, not measured; the property must hold for any.
var driftQuests = map[int]int{6: 1, 14: 1, 24: 2}

// driftHero levels one hero through a table and returns every problem, the first per kind.
type driftHero struct {
	db     *data.DB
	b      *Build
	class  string
	p      *d2.Player
	base   [4]int
	quests map[int]int // quest skill points by clvl; nil: driftQuests
	bonus  bool        // +skills from gear: +1 to every owned skill, +3 to a skill the hero does not own
	log    []string
}

func newDriftHero(t *testing.T, db *data.DB, b *Build, bonus bool) *driftHero {
	t.Helper()
	cls := classByName(b.Class)
	if cls.String() == "" || !strings.EqualFold(cls.String(), b.Class) {
		t.Fatalf("table %s: class %q unknown", b.Name, b.Class)
	}
	c := db.ClassByName(cls.String())
	h := &driftHero{db: db, b: b, class: b.Class, bonus: bonus, base: [4]int{c.Str, c.Dex, c.Vit, c.Int}}
	h.p = &d2.Player{Class: cls, Level: 1}
	if c.StartSkill != "" {
		s := db.SkillByName(c.StartSkill)
		h.p.Skills = append(h.p.Skills, d2.Skill{ID: s.ID, Level: 1})
	}
	if bonus {
		// a skill from the table's last row the hero will not own for a long time: an item gives it 3 levels now
		last := b.Rows[len(b.Rows)-1].Skills
		if len(last) > 0 {
			if s := db.SkillByName(last[0].Skill); s != nil {
				i := slices.IndexFunc(h.p.Skills, func(k d2.Skill) bool { return k.ID == s.ID })
				if i < 0 {
					h.p.Skills, i = append(h.p.Skills, d2.Skill{ID: s.ID}), len(h.p.Skills)
				}
				h.p.Skills[i].Bonus = 3
			}
		}
	}
	h.sync()
	return h
}

func (h *driftHero) sync() {
	h.p.Strength, h.p.Dexterity, h.p.Vitality, h.p.Energy = h.base[0], h.base[1], h.base[2], h.base[3]
	for i := range h.p.Skills {
		if h.bonus {
			h.p.Skills[i].Bonus = max(h.p.Skills[i].Bonus, 1)
			h.p.Strength += 5 // a +5 Str item: panel values differ from the base ones
		}
	}
}

func (h *driftHero) have() Have {
	base := h.base
	hv := HaveFor(h.db, h.p, &base)
	hv.Floor = (&Leveler{}).floor(h.p)
	return hv
}

// levelUp grants clvl's points and spends them as the leveler would; it returns the skill actions.
func (h *driftHero) levelUp(lv int) []Action {
	h.p.Level = lv
	h.p.StatPoints += 5
	q := driftQuests
	if h.quests != nil {
		q = h.quests
	}
	h.p.SkillPoints += 1 + q[lv]
	code := ClassCode(h.db, h.p.Class.String())
	var skills []Action
	for _, a := range h.b.Plan(h.have(), DBRule(h.db, code), nil) {
		if a.Kind == KindStat {
			h.base[a.Attr]++
			h.p.StatPoints--
			continue
		}
		skills = append(skills, a)
		h.p.SkillPoints--
		s := h.db.SkillByName(a.Skill)
		found := false
		for i := range h.p.Skills {
			if h.p.Skills[i].ID == s.ID {
				h.p.Skills[i].Level++
				found = true
			}
		}
		if !found {
			h.p.Skills = append(h.p.Skills, d2.Skill{ID: s.ID, Level: 1})
		}
	}
	h.sync()
	return skills
}

// prefixProblem is the test's own prefix check (independent of Build.Drift): the spent points per skill equal the
// first n entries of the table's point order.
func prefixProblem(b *Build, spent map[string]int, questPts int) string {
	var seq []string
	q := questPts
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			for i := 0; i < sp.Points; i++ {
				if sp.Quest != "" {
					if q == 0 {
						continue
					}
					q--
				}
				seq = append(seq, fmt.Sprintf("%s@%d", sp.Skill, r.Clvl))
			}
		}
	}
	n := 0
	for _, v := range spent {
		n += v
	}
	want := map[string]int{}
	for i := 0; i < n && i < len(seq); i++ {
		want[seq[i][:strings.LastIndex(seq[i], "@")]]++
	}
	var bad []string
	for k := range union(spent, want) {
		if spent[k] != want[k] {
			bad = append(bad, fmt.Sprintf("%s=%d want %d", k, spent[k], want[k]))
		}
	}
	sort.Strings(bad)
	if len(bad) == 0 {
		return ""
	}
	next := "end"
	if n < len(seq) {
		next = seq[n]
	}
	return fmt.Sprintf("%d spent, not the table prefix: %s (next row %s)", n, strings.Join(bad, " "), next)
}

func union(a, b map[string]int) map[string]bool {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	return m
}

// staticProblems are the rows the game can never take at their own level: a skill of another class or unknown, a
// required level above the row's clvl, a prerequisite not bought in an earlier point of the table.
func staticProblems(b *Build, db *data.DB) []string {
	var out []string
	code := ClassCode(db, b.Class)
	bought := map[string]int{}
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			s := db.SkillByName(sp.Skill)
			switch {
			case s == nil:
				out = append(out, fmt.Sprintf("clvl %d %s: not a skill", r.Clvl, sp.Skill))
				continue
			case s.Class != code:
				out = append(out, fmt.Sprintf("clvl %d %s: a %s skill", r.Clvl, sp.Skill, s.Class))
			case s.ReqLevel > r.Clvl && sp.Quest == "":
				out = append(out, fmt.Sprintf("clvl %d %s: needs clvl %d", r.Clvl, sp.Skill, s.ReqLevel))
			}
			if bought[sp.Skill] == 0 {
				for _, rq := range s.ReqSkills {
					if rq != "" && bought[rq] == 0 {
						out = append(out, fmt.Sprintf("clvl %d %s: prerequisite %s not in an earlier row", r.Clvl, sp.Skill, rq))
					}
				}
			}
			bought[sp.Skill] += sp.Points
		}
	}
	// the starting skill's free level counts toward the skill's maximum (skills.txt maxlvl 20)
	if c := db.ClassByName(classByName(b.Class).String()); c != nil && c.StartSkill != "" {
		if s := db.SkillByName(c.StartSkill); s != nil && bought[s.Key]+1 > s.MaxLevel {
			out = append(out, fmt.Sprintf("%s: %d points plus the free start level pass the maximum %d", s.Key, bought[s.Key], s.MaxLevel))
		}
	}
	for k, n := range bought {
		if s := db.SkillByName(k); s != nil && n > s.MaxLevel {
			out = append(out, fmt.Sprintf("%s: %d points pass the maximum %d", k, n, s.MaxLevel))
		}
	}
	return out
}

func driftTables() []string {
	seen := map[string]bool{}
	var names []string
	for name, file := range buildFiles {
		if !seen[file] {
			seen[file] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func TestEveryTableStaysOnItsRows(t *testing.T) {
	geartest.Need(t)
	db := driftDB(t)
	fresh := map[string]string{}
	for _, c := range earlyClasses {
		fresh[SelectBuild(c.name, 1, nil)] = c.name
	}
	var report []string
	for _, name := range driftTables() {
		b, err := LoadBuild(name, "")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, p := range staticProblems(b, db) {
			report = append(report, fmt.Sprintf("%s (%s) data: %s", name, b.Class, p))
		}
		plain, gearHero := newDriftHero(t, db, b, false), newDriftHero(t, db, b, true)
		var first []string
		for lv := 2; lv <= 30; lv++ {
			a, g := plain.levelUp(lv), gearHero.levelUp(lv)
			if fmt.Sprint(a) != fmt.Sprint(g) && len(first) < 3 {
				first = append(first, fmt.Sprintf("clvl %d: item +skills changed the spend: %v vs %v", lv, a, g))
			}
			for _, act := range a {
				if act.Prereq && !tableNames(b)[act.Skill] && len(first) < 3 {
					first = append(first, fmt.Sprintf("clvl %d: bought prerequisite %s that the table never lists", lv, act.Skill))
				}
			}
			hv := plain.have()
			spent := map[string]int{}
			for k, v := range hv.Skills {
				if v -= hv.Free[k]; v > 0 {
					spent[k] = v
				}
			}
			if p := prefixProblem(b, spent, hv.QuestPts); p != "" && len(first) < 3 {
				first = append(first, fmt.Sprintf("clvl %d: %s", lv, p))
			}
			if d := b.Drift(hv); d != "" && len(first) < 3 {
				first = append(first, fmt.Sprintf("clvl %d: drift: %s", lv, d))
			}
			if class, ok := fresh[name]; ok {
				if got := SelectBuild(class, lv, OwnedSkills(db, plain.p)); got != name && len(first) < 3 {
					first = append(first, fmt.Sprintf("clvl %d: SelectBuild switched the fresh %s to %q", lv, class, got))
				}
			}
		}
		for _, f := range first {
			report = append(report, fmt.Sprintf("%s (%s) %s", name, b.Class, f))
		}
		_, why := b.PlanWhy(plain.have(), DBRule(db, ClassCode(db, plain.p.Class.String())), nil)
		t.Logf("%s: clvl 30 holds %d skill points, %d stat points (blockers %v)", name, plain.p.SkillPoints, plain.p.StatPoints, why)
	}
	for _, r := range report {
		t.Error(r)
	}
}

func tableNames(b *Build) map[string]bool {
	m := map[string]bool{}
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			m[sp.Skill] = true
		}
	}
	return m
}

// The runtime check (invariant build-drift) on the seed 2710 shape and on a Paladin: a held point is not drift, a
// point bought from a later row is, and the line names the table and the skill. Item +skills never count.
func TestDriftForNamesTheFirstDivergence(t *testing.T) {
	geartest.Need(t)
	db := driftDB(t)
	for _, name := range []string{SorceressFireBall, PaladinV2} {
		b, err := LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		h := newDriftHero(t, db, b, true)
		for lv := 2; lv <= 11; lv++ {
			h.levelUp(lv)
		}
		h.p.SkillPoints++ // a point the next row cannot take yet: held
		base := h.base
		floor := (&Leveler{}).floor(h.p)
		if d := DriftFor(db, h.p, &base, floor, b); d != "" {
			t.Fatalf("%s: held point flagged: %s", name, d)
		}
		// stats: one Energy point more than the table's first points
		base[Ene]++
		if d := DriftFor(db, h.p, &base, floor, b); !strings.Contains(d, "energy") {
			t.Errorf("%s: energy point not flagged: %q", name, d)
		}
		base[Ene]--
		// spend it on the table's last skill instead (a later row)
		last := b.Rows[len(b.Rows)-1].Skills[0].Skill
		s := db.SkillByName(last)
		found := false
		for i := range h.p.Skills {
			if h.p.Skills[i].ID == s.ID {
				h.p.Skills[i].Level++
				found = true
			}
		}
		if !found {
			h.p.Skills = append(h.p.Skills, d2.Skill{ID: s.ID, Level: 1})
		}
		h.p.SkillPoints--
		d := DriftFor(db, h.p, &base, floor, b)
		if !strings.Contains(d, last) || !strings.Contains(d, b.Name) {
			t.Errorf("%s: drift line %q does not name %s and the table", name, d, last)
		}
	}
}

// Seed 2711 (earned Sorceress run): the Den of Evil point sits in the clvl 5 row but was claimed after clvl 6, so the
// hero spent the clvl 6 Static Field point first and then the Den point on Fire Bolt. That is not drift (a point the
// hero does not hold cannot be spent); a quest point spent on a later row's skill while a table row is open still is.
func TestDriftLateQuestPointIsNotDrift(t *testing.T) {
	geartest.Need(t)
	for _, name := range []string{SorceressFireBall, PaladinV2, "amazon_bow_normal30"} {
		b, err := LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		// Table rows in point order, quest points taken from the table's first quest row.
		var plain, quest []string
		qi := -1
		for _, r := range b.Rows {
			for _, sp := range r.Skills {
				if sp.Quest != "" && qi < 0 {
					qi = len(plain)
					quest = append(quest, sp.Skill)
					continue
				}
				if sp.Quest == "" {
					plain = append(plain, sp.Skill)
				}
			}
			if qi >= 0 && len(plain) > qi+1 {
				break
			}
		}
		if qi < 0 {
			t.Fatalf("%s: no quest row", name)
		}
		free := map[string]int{}
		if name == SorceressFireBall {
			free["Fire Bolt"] = 1
		}
		have := func(spent []string, q int) Have {
			h := Have{Level: 12, QuestPts: q, Skills: map[string]int{}, Free: free}
			for _, s := range spent {
				h.Skills[s]++
			}
			for k, v := range free {
				h.Skills[k] += v
			}
			return h
		}
		// the quest point arrives (held, unspent) after the point behind its row was spent
		late := plain[:qi+1]
		if d := b.Drift(have(late, 1)); d != "" {
			t.Errorf("%s: late quest point flagged: %s", name, d)
		}
		// and once spent (QuestPoints counts held and spent ones)
		if d := b.Drift(have(append(append([]string{}, late...), quest...), 1)); d != "" {
			t.Errorf("%s: late quest point spent is flagged: %s", name, d)
		}
		// a real drift stays: the table's last skill bought instead
		last := b.Rows[len(b.Rows)-1].Skills[0].Skill
		bad := append(append([]string{}, plain[:qi]...), last)
		if d := b.Drift(have(bad, 1)); !strings.Contains(d, last) {
			t.Errorf("%s: drift to %s not flagged: %q", name, last, d)
		}
	}
}

// A quest skill point that comes late (task builddrift3, Earned arms 2026-12-23: Radament not done at clvl 16) leaves a
// table skill whose prerequisite only a quest row lists: the planner buys the prerequisite out of the level point
// (Howl for Taunt) and the table's own point for it is paid already. That is not drift: the invariant row build-drift
// fired on it for the Barbarian every level from 16 to 19. (The Paladin line of the same card, Charge held by the
// points desk while Zeal goes in, is the desk's: internal/points.)
func TestPrerequisiteBoughtBeforeItsQuestPointIsNotDrift(t *testing.T) {
	geartest.Need(t)
	db := driftDB(t)
	b, err := LoadBuild("sololeveling_barbarian_start", "")
	if err != nil {
		t.Fatal(err)
	}
	hero := newDriftHero(t, db, b, false)
	hero.quests = map[int]int{5: 1} // Den of Evil on time, Radament never
	for lv := 2; lv <= 20; lv++ {
		hero.levelUp(lv)
		hv := hero.have()
		if d := b.Drift(hv); d != "" {
			t.Errorf("clvl %d: drift: %s", lv, d)
		}
		if lv == 16 && hv.Skills["Howl"] != 1 {
			t.Errorf("clvl 16: want the prerequisite Howl bought for Taunt, have %v", hv.Skills)
		}
	}
}
