package combat

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// Card kolbotskills (docs/research/kolbot-skill-matrix-2026-12-05.md): the Kolbot scaffold rows are data, inert for a
// character without the skill and for every table that exists today.

const tableRotationsGolden = "testdata/tablerotations.golden.txt"

// profileRowNames lists every skill a profile row names, by section, so a typo or a skill of another class fails.
func profileRowNames(p *Profile) map[string][]string {
	out := map[string][]string{}
	add := func(section string, names ...string) {
		for _, n := range names {
			if n != "" {
				out[section] = append(out[section], n)
			}
		}
	}
	for n := range p.Layout {
		add("layout", n)
	}
	for _, b := range p.Bands {
		add("band requires", b.Requires)
		add("band attack", b.Attack...)
		for _, a := range b.Aura {
			add("band aura", a.Name)
		}
	}
	for _, a := range p.Aura {
		add("aura", a.Name)
	}
	for _, g := range p.Buffs {
		add("buffs", g...)
	}
	add("avoid", p.Avoid...)
	add("lifePrice", p.LifePrice...)
	add("traps", p.Traps...)
	for _, r := range p.Marks {
		add("marks", r.Name)
	}
	for _, r := range p.Moves {
		add("moves", r.Name)
	}
	for _, r := range p.Presses {
		add("presses", r.Name)
	}
	for _, r := range p.Aims {
		add("aims", r.Name)
	}
	for _, r := range p.CorpseAims {
		add("corpseAims", r.Name)
	}
	for _, r := range p.Recasts {
		add("recasts", r.Name)
	}
	if p.Minions != nil {
		for _, g := range p.Minions.Groups {
			add("minions", g.Skills...)
		}
	}
	if n := p.Necro; n != nil {
		for _, s := range n.Summons {
			add("necro summons", s.Name)
		}
		for _, c := range n.Curses {
			add("necro curses", c.Name)
		}
		add("necro explosion", n.Explosion)
	}
	return out
}

// Every skill a profile names, in any section, is a row of the capability table and belongs to the profile's class.
// Necromancer golems list two spellings of one skill where the catalog name is U, so one of them must resolve.
func TestEveryProfileRowNamesASkillOfItsClass(t *testing.T) {
	raw, err := os.ReadFile("../../data/capabilities/capabilities.json")
	if err != nil {
		t.Fatal(err)
	}
	var caps struct {
		Skills  map[string]struct{ Class string }
		Generic map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &caps); err != nil || len(caps.Skills) == 0 {
		t.Fatalf("capabilities.json: %v (%d skills)", err, len(caps.Skills))
	}
	ok := func(class, n string) bool {
		if _, g := caps.Generic[n]; g {
			return true
		}
		r, found := caps.Skills[n]
		return found && r.Class == class
	}
	rows := 0
	for i := range Profiles() {
		p := &Profiles()[i]
		for section, names := range profileRowNames(p) {
			for _, n := range names {
				rows++
				if !ok(p.Class, n) {
					t.Errorf("%s %s: %q is not a %s skill of the capability table", p.ProfileID(), section, n, p.Class)
				}
			}
		}
		if p.Necro != nil {
			found := false
			for _, n := range p.Necro.Golems {
				found = found || ok(p.Class, n)
			}
			if !found {
				t.Errorf("%s: no golem name resolves: %v", p.ProfileID(), p.Necro.Golems)
			}
		}
	}
	if rows < 500 {
		t.Fatalf("only %d rows checked", rows)
	}
}

// With D2LOD_SKILLS_TXT set to a skills.txt the same names are checked against the game's own table and class codes.
func TestProfileRowsAgainstRealSkillsTxt(t *testing.T) {
	path := os.Getenv("D2LOD_SKILLS_TXT")
	if path == "" {
		t.Skip("set D2LOD_SKILLS_TXT to a skills.txt to check profile skill names against it")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	hdr := strings.Split(lines[0], "\t")
	col := func(n string) int {
		for i, h := range hdr {
			if h == n {
				return i
			}
		}
		t.Fatalf("no column %q", n)
		return -1
	}
	cn, cc := col("skill"), col("charclass")
	class := map[string]string{}
	for _, l := range lines[1:] {
		f := strings.Split(l, "\t")
		if len(f) > cc && f[cn] != "" {
			class[f[cn]] = f[cc]
		}
	}
	code := map[string]string{"sorceress": "sor", "paladin": "pal", "amazon": "ama", "necromancer": "nec", "barbarian": "bar", "druid": "dru", "assassin": "ass"}
	for i := range Profiles() {
		p := &Profiles()[i]
		for section, names := range profileRowNames(p) {
			for _, n := range names {
				if n == "Attack" {
					continue
				}
				if c, found := class[n]; !found && !(p.Necro != nil && strings.Contains(n, " Golem")) {
					t.Errorf("%s %s: %q is not in skills.txt", p.ProfileID(), section, n)
				} else if found && c != code[p.Class] {
					t.Errorf("%s %s: %q is a %q skill", p.ProfileID(), section, n, c)
				}
			}
		}
	}
}

// A hero who owns none of the scaffolded skills gets only the unconditioned band: every band that names a requirement
// is skipped, every attack named is the last band's. Written over all profiles (seven classes).
func TestProfileRowsAreInertWithoutTheSkill(t *testing.T) {
	none := func(n string) bool { return n == "Attack" }
	for i := range Profiles() {
		p := &Profiles()[i]
		var base []string
		for _, b := range p.Bands {
			if b.Requires == "" && b.MinLevel == 0 {
				base = b.Attack
			}
		}
		got := p.AttackNames(99, none)
		if strings.Join(got, ",") != strings.Join(base, ",") {
			t.Errorf("%s: a hero with no skill attacks with %v, want the base band %v", p.ProfileID(), got, base)
		}
	}
}

// bought: the skills a plan table has bought by each character level (rows are cumulative).
func tableBought(t *testing.T, raw []byte) (class, combat string, byLevel map[int]map[string]bool, ok bool) {
	t.Helper()
	var b struct {
		Class  string `json:"class"`
		Combat string `json:"combat"`
		Rows   []struct {
			Clvl   int `json:"clvl"`
			Skills []struct {
				Skill string `json:"skill"`
			} `json:"skills"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &b); err != nil || len(b.Rows) == 0 || b.Class == "" {
		return "", "", nil, false
	}
	byLevel = map[int]map[string]bool{}
	have := map[string]bool{}
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			have[s.Skill] = true
		}
		cp := map[string]bool{}
		for n := range have {
			cp[n] = true
		}
		byLevel[r.Clvl] = cp
	}
	return b.Class, b.Combat, byLevel, true
}

// tableRotations renders, for every plan table and level, what its profile plays with the skills the table has bought:
// attack order, upkeep groups and aura ladder, each cut to the owned skills. A scaffold row for a skill no table buys
// cannot change a line; a new table or profile edit that does shows as a diff of the golden file.
func tableRotations(t *testing.T) string {
	t.Helper()
	ents, err := plandata.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), "build-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := plandata.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		class, combat, byLevel, ok := tableBought(t, raw)
		if !ok {
			continue
		}
		var c d2.Class
		for k := d2.Class(0); k < 7; k++ {
			if strings.EqualFold(k.String(), class) {
				c = k
			}
		}
		pr, err := LookupProfile(c, Build(combat))
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		var lv []int
		for l := range byLevel {
			lv = append(lv, l)
		}
		sort.Ints(lv)
		for _, l := range lv {
			have := byLevel[l]
			known := func(n string) bool { return n == "Attack" || have[n] }
			cut := func(names []string) string {
				var o []string
				for _, n := range names {
					if known(n) {
						o = append(o, n)
					}
				}
				return strings.Join(o, "|")
			}
			var groups []string
			for _, g := range pr.Buffs {
				if c := cut(g); c != "" { // an upkeep group the table never buys is not part of what it plays
					groups = append(groups, "["+c+"]")
				}
			}
			var auras []string
			for _, a := range pr.AuraLadder(l, known) {
				auras = append(auras, a.Name)
			}
			lines = append(lines, fmt.Sprintf("%s clvl %d: attack %s; buffs %s; auras %s", e.Name(), l, cut(pr.AttackNames(l, known)),
				strings.Join(groups, ""), cut(auras)))
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

func TestScaffoldRowsLeaveEveryExistingTableUnchanged(t *testing.T) {
	got := tableRotations(t)
	if os.Getenv("D2LOD_WRITE_GOLDEN") != "" {
		if err := os.WriteFile(tableRotationsGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(filepath.FromSlash(tableRotationsGolden))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < len(gl) && i < len(wl); i++ {
			if gl[i] != wl[i] {
				t.Fatalf("a table now plays differently (golden %s, regenerate with D2LOD_WRITE_GOLDEN=1 only for a deliberate change):\n got  %s\n want %s", tableRotationsGolden, gl[i], wl[i])
			}
		}
		t.Fatalf("table rotations: %d lines, golden has %d", len(gl), len(wl))
	}
}
