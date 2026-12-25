package plandata_test

import (
	"reflect"
	"strings"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/leveler"
)

const (
	sorcNormal30    = "sorceress_normal30"
	sorcNormal30Vit = "sorceress_normal30_vit"
	sorcNormal30Str = "sorceress_normal30_str"
)

func TestSorceressNormal30Loads(t *testing.T) {
	b, err := leveler.LoadBuild(sorcNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	if b.Class != "sorceress" || b.Combat != "cold" || b.Respec != 0 {
		t.Errorf("class %q combat %q respec %d", b.Class, b.Combat, b.Respec)
	}
	if first, last := b.Rows[0].Clvl, b.Rows[len(b.Rows)-1].Clvl; first != 2 || last != 30 {
		t.Errorf("rows %d..%d, want 2..30", first, last)
	}
	if got := leveler.TableCombat(sorcNormal30); got != "cold" {
		t.Errorf("combat profile %q", got)
	}
}

// Option A (user decision 2026-11-30): the table follows the community-standard order. The opt-in _vit table keeps v3's
// stats (Vitality first, no Energy); the default has had the Energy stats since 2026-12-02; one skill point per row from clvl 2, and Warmth, Energy Shield and every blocked skill are never bought.
func TestSorcNormal30RowsVsV3(t *testing.T) {
	n, err := leveler.LoadBuild(sorcNormal30Vit, "")
	if err != nil {
		t.Fatal(err)
	}
	v3, err := leveler.LoadBuild(leveler.FallbackV3, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(n.Rows) != 29 {
		t.Fatalf("%d rows", len(n.Rows))
	}
	for i, r := range n.Rows {
		if r.Attr != v3.Rows[i].Attr {
			t.Errorf("clvl %d stats differ from v3: %v vs %v", r.Clvl, r.Attr, v3.Rows[i].Attr)
		}
		level := 0
		for _, s := range r.Skills {
			if s.Quest == "" {
				level += s.Points
			}
			switch s.Skill {
			case "Lightning", "Chain Lightning", "Lightning Mastery", "Charge", "Warmth", "Energy Shield", "Nova":
				t.Errorf("clvl %d spends %s", r.Clvl, s.Skill)
			}
			if combat.Blocked(s.Skill) || (!combat.Playable(s.Skill) && s.Skill != "Telekinesis") { // Telekinesis only opens Teleport
				t.Errorf("clvl %d spends %s (blocked %v, playable %v)", r.Clvl, s.Skill, combat.Blocked(s.Skill), combat.Playable(s.Skill))
			}
		}
		if level != 1 {
			t.Errorf("clvl %d spends %d level points", r.Clvl, level)
		}
	}
}

// The skills after the rows of clvl 6, 12, 18, 21 and 24 (the quest points of Den and Radament counted): the community
// consensus (Icy Veins, Maxroll) with Nova replaced by Charged Bolt (Nova is not playable on d2d), Teleport at 18 and
// Blizzard from 24; no respec, so Blizzard takes the points the guides put on Nova.
func TestSorcNormal30CommunityOrder(t *testing.T) {
	b, err := leveler.LoadBuild(sorcNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]map[string]int{
		6:  {"Charged Bolt": 5, "Frost Nova": 1},
		12: {"Charged Bolt": 8, "Frost Nova": 1, "Static Field": 1, "Telekinesis": 1, "Frozen Armor": 1},
		18: {"Charged Bolt": 14, "Frost Nova": 1, "Static Field": 1, "Telekinesis": 1, "Frozen Armor": 1, "Teleport": 1},
		21: {"Charged Bolt": 16, "Frost Nova": 1, "Static Field": 1, "Telekinesis": 1, "Frozen Armor": 1, "Teleport": 1, "Ice Bolt": 1},
		24: {"Charged Bolt": 16, "Frost Nova": 1, "Static Field": 1, "Telekinesis": 1, "Frozen Armor": 1, "Teleport": 1, "Ice Bolt": 1, "Ice Blast": 1, "Glacial Spike": 1, "Blizzard": 1},
	}
	have := map[string]int{}
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
		}
		if w, ok := want[r.Clvl]; ok && !reflect.DeepEqual(have, w) {
			t.Errorf("clvl %d: %v, want %v", r.Clvl, have, w)
		}
	}
	if have["Blizzard"] != 7 || have["Frost Nova"] != 1 || have["Glacial Spike"] != 3 {
		t.Errorf("clvl 30: Blizzard %d (want 7), Frost Nova %d (want 1), Glacial Spike %d (want 3, two from Izual)", have["Blizzard"], have["Frost Nova"], have["Glacial Spike"])
	}
}

// Two builds: the Paladin table is not touched by the Sorceress change. PALDIFFS: Holy Fire 4 replaces Smite and Charge.
func TestPaladinV2TableUnchanged(t *testing.T) {
	b, err := leveler.LoadBuild(leveler.PaladinV2, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]map[string]int{
		6:  {"Might": 4, "Sacrifice": 1, "Prayer": 1},
		18: {"Might": 7, "Sacrifice": 1, "Prayer": 1, "Holy Bolt": 1, "Zeal": 4, "Holy Fire": 4, "Blessed Hammer": 1},
		30: {"Might": 7, "Sacrifice": 1, "Prayer": 1, "Holy Bolt": 1, "Zeal": 4, "Holy Fire": 4, "Blessed Hammer": 13, "Blessed Aim": 1, "Concentration": 1},
	}
	have := map[string]int{}
	for _, r := range b.Rows {
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
		}
		if w, ok := want[r.Clvl]; ok && !reflect.DeepEqual(have, w) {
			t.Errorf("paladin clvl %d: %v, want %v", r.Clvl, have, w)
		}
	}
}

// A fresh Sorceress gets the SoloLeveling Fire Ball table since 2026-12-24 (card slsorcdefault; the sorcfireball table before); sorceress_normal30 is opt-in.
func TestDefaultSorceressTableUnchanged(t *testing.T) {
	if got := leveler.SelectBuild("sorceress", 1, nil); got != leveler.SorceressSoloLeveling {
		t.Errorf("fresh sorceress table %q, want %q", got, leveler.SorceressSoloLeveling)
	}
	if got := leveler.DefaultBuildName("sorceress"); got != "fallback" {
		t.Errorf("sorceress default %q", got)
	}
}

// Two classes: the Sorceress table is refused for a Paladin and the Paladin table for a Sorceress, naming the class.
func TestNormal30TablesAreClassBound(t *testing.T) {
	for table, class := range map[string]string{sorcNormal30: "sorceress", leveler.PaladinV2: "paladin"} {
		b, err := leveler.LoadBuild(table, "")
		if err != nil || b.Class != class {
			t.Fatalf("%s: %v class %q", table, err, b.Class)
		}
	}
	if _, err := leveler.LoadBuild("no_such_normal30", ""); err == nil || !strings.Contains(err.Error(), "no_such_normal30") {
		t.Errorf("unknown table error %v", err)
	}
}

// Every skill exists, belongs to the class and its ReqLevel is met by the row (skipped without the install tables).
func TestSorceressNormal30AgainstRealTables(t *testing.T) {
	db, err := data.Open("/tmp/d2mpq", t.TempDir())
	if err != nil {
		t.Skip("no real install tables: " + err.Error())
	}
	b, _ := leveler.LoadBuild(sorcNormal30, "")
	cc := db.ClassByName("sorceress")
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			s := db.SkillByName(sp.Skill)
			if s == nil || s.Class != cc.Code {
				t.Errorf("clvl %d: %s missing or not a Sorceress skill", r.Clvl, sp.Skill)
			} else if s.ReqLevel > r.Clvl {
				t.Errorf("clvl %d: %s needs clvl %d", r.Clvl, sp.Skill, s.ReqLevel)
			}
		}
	}
}

// User decision 2026-12-02: the default table is the Energy one. Against the opt-in _vit table (the old default) it differs
// only in stats: same skills, 24 Energy points at clvl 5 to 16, the stat total per level unchanged, the 3/2 split of
// docs/research/sorceress-stall-diagnosis-2026-12-02.md. _vit has no Energy.
func TestSorcNormal30DefaultIsEnergy(t *testing.T) {
	d, err := leveler.LoadBuild(sorcNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	v, err := leveler.LoadBuild(sorcNormal30Vit, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Class != d.Class || v.Combat != d.Combat || len(v.Rows) != len(d.Rows) {
		t.Fatalf("shape differs: %q %q %d rows", v.Class, v.Combat, len(v.Rows))
	}
	energy := 0
	for i, r := range d.Rows {
		if !reflect.DeepEqual(r.Skills, v.Rows[i].Skills) {
			t.Errorf("clvl %d skills differ from _vit", r.Clvl)
		}
		if sum(r.Attr) != sum(v.Rows[i].Attr) {
			t.Errorf("clvl %d stat total %d, _vit %d", r.Clvl, sum(r.Attr), sum(v.Rows[i].Attr))
		}
		energy += r.Attr[leveler.Ene]
		if v.Rows[i].Attr[leveler.Ene] != 0 {
			t.Errorf("_vit gained Energy at clvl %d", r.Clvl)
		}
		if r.Clvl >= 5 && r.Clvl <= 16 && (r.Attr[leveler.Ene] != 2 || r.Attr[leveler.Vit] != 3) {
			t.Errorf("clvl %d default stats %v, want vitality 3 energy 2", r.Clvl, r.Attr)
		}
	}
	if energy != 24 {
		t.Errorf("default spends %d Energy, want 24", energy)
	}
}

func sum(a [4]int) (n int) {
	for _, v := range a {
		n += v
	}
	return n
}

// Card sorcstr (user decision 2026-12-02): the opt-in _str table is the default plus 5 Strength points at clvl 11 to 13
// taken from Vitality: same skills, Energy and per-level stat total, Strength 15 (Leather Armor) by clvl 13, and the
// Paladin plan untouched by it.
func TestSorcNormal30StrOptIn(t *testing.T) {
	d, err := leveler.LoadBuild(sorcNormal30, "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := leveler.LoadBuild(sorcNormal30Str, "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Class != d.Class || s.Combat != d.Combat || len(s.Rows) != len(d.Rows) {
		t.Fatalf("shape differs: %q %q %d rows", s.Class, s.Combat, len(s.Rows))
	}
	str, vit := 0, 0
	for i, r := range s.Rows {
		o := d.Rows[i]
		if !reflect.DeepEqual(r.Skills, o.Skills) || sum(r.Attr) != sum(o.Attr) || r.Attr[leveler.Ene] != o.Attr[leveler.Ene] {
			t.Errorf("clvl %d differs from the default beyond Strength/Vitality", r.Clvl)
		}
		if (r.Clvl < 11 || r.Clvl > 13) && r.Attr != o.Attr {
			t.Errorf("clvl %d stats %v differ from default %v outside 11-13", r.Clvl, r.Attr, o.Attr)
		}
		str += r.Attr[leveler.Str] - o.Attr[leveler.Str]
		vit += o.Attr[leveler.Vit] - r.Attr[leveler.Vit]
		if r.Clvl <= 13 && 10+str > 15 {
			t.Errorf("clvl %d strength %d, want at most 15", r.Clvl, 10+str)
		}
	}
	if str != 5 || vit != 5 {
		t.Errorf("moved %d Strength from %d Vitality, want 5 from 5", str, vit)
	}
}

// Second build for the rule: the default and the _vit table keep Strength 10 until clvl 25, so the Strength rows are
// specific to the _str table.
func TestSorcStrRowsOnlyInStrTable(t *testing.T) {
	for _, name := range []string{sorcNormal30, sorcNormal30Vit} {
		b, err := leveler.LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range b.Rows {
			if r.Clvl < 25 && r.Attr[leveler.Str] != 0 {
				t.Errorf("%s clvl %d spends Strength %d", name, r.Clvl, r.Attr[leveler.Str])
			}
		}
	}
}
