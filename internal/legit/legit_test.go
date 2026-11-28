package legit

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/cheat/d2s"
	"d2lod-bot/internal/data"
)

// synth builds table-free test tables for two classes: base stats as charstats would give them, 30 skills each
// (skill 1 needs skill 0, skill 2 needs level 6), and a made-up experience curve.
func synth() Tables {
	t := Tables{
		Classes: []*data.CharClass{
			{ID: 1, Name: "Sorceress", Code: "sor", Str: 10, Int: 35, Dex: 25, Vit: 10, StatPerLevel: 5},
			{ID: 3, Name: "Paladin", Code: "pal", Str: 25, Int: 15, Dex: 20, Vit: 25, StatPerLevel: 5},
		},
		Exp: &data.Experience{MaxLevel: 99},
	}
	for n := 1; n < 100; n++ {
		t.Exp.Row[n] = int64(1000 * n * n)
	}
	for _, c := range []struct {
		code  string
		first int
	}{{"sor", 36}, {"pal", 96}} {
		for i := 0; i < 30; i++ {
			s := &data.Skill{ID: c.first + i, Key: fmt.Sprintf("%s-%d", c.code, i), Class: c.code, MaxLevel: 20, ReqLevel: 1}
			if i == 1 {
				s.ReqSkills[0] = c.code + "-0"
			}
			if i >= 2 {
				s.ReqLevel = 6
			}
			t.Skills = append(t.Skills, s)
		}
	}
	return t
}

var classIDs = map[string]int{"Sorceress": 1, "Paladin": 3}

// legalHero spends exactly the budget of class, level and the normal-difficulty quests: every stat point into
// vitality, skill points into skill 0 then skill 1.
func legalHero(t *testing.T, tb Tables, class string, level int, quests ...string) Hero {
	t.Helper()
	a, err := Budget(tb, BudgetIn{Class: class, Level: level, Quests: Quests{quests}})
	if err != nil {
		t.Fatal(err)
	}
	h := Hero{ClassID: classIDs[class], HeaderLevel: level, Level: level, Exp: uint32(a.ExpMin), Flags: d2s.FlagExpansion}
	h.Active[0] = 0x80
	h.Stats = a.BaseStats
	h.Stats[3] += a.StatPoints
	pts := a.SkillPoints
	for i := 0; pts > 0; i++ {
		n := min(pts, 20)
		h.SkillBlock[i] = byte(n)
		pts -= n
	}
	for _, id := range quests {
		q, _ := questFact(id)
		h.Quests[0][q.Word] = 0x2001
	}
	h.Quests[0][actBoss[0][0]] = 1 // act 2 open, enough for the quests used here
	h.Quests[0][actBoss[1][0]] = 1
	h.Quests[0][actBoss[2][0]] = 1
	h.Quests[0][actBoss[3][0]] = 1
	return h
}

func impossibles(r Report) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Severity == Impossible {
			out = append(out, f.Rule)
		}
	}
	return out
}

func TestBudgetTwoClasses(t *testing.T) {
	tb := synth()
	for _, c := range []struct {
		class string
		base  int
	}{{"Sorceress", 80}, {"Paladin", 85}} {
		a, err := Budget(tb, BudgetIn{Class: c.class, Level: 24, Quests: Quests{{"den_of_evil", "radament", "lam_esen"}}})
		if err != nil {
			t.Fatal(err)
		}
		if a.BaseStats[0]+a.BaseStats[1]+a.BaseStats[2]+a.BaseStats[3] != c.base || a.StatPoints != 5*23+5 || a.SkillPoints != 23+2 || a.BookPoints != 1 {
			t.Errorf("%s: %+v", c.class, a)
		}
		if a.PurseCap != 240000 || a.StashCap != 2500000 || !a.RiteOpen || a.ExpMin != 1000*23*23 || a.ExpMax != 1000*24*24-1 {
			t.Errorf("%s caps: %+v", c.class, a)
		}
		// Nightmare and Hell pay again: Izual in three difficulties is 6 points.
		all, _ := Budget(tb, BudgetIn{Class: c.class, Level: 60, Quests: Quests{{"izual"}, {"izual"}, {"izual"}}, Difficulty: 2})
		if all.SkillPoints != 59+6 || !all.RiteOpen {
			t.Errorf("%s hell: %+v", c.class, all)
		}
		prev := -1
		for l := 1; l <= 99; l++ {
			a, _ := Budget(tb, BudgetIn{Class: c.class, Level: l})
			if a.SkillPoints <= prev && l > 1 {
				t.Fatalf("not monotone at %d", l)
			}
			prev = a.SkillPoints
		}
	}
}

func TestBudgetErrorsNameTheInput(t *testing.T) {
	tb := synth()
	for in, want := range map[*BudgetIn]string{
		{Class: "Druid", Level: 5}:                                 "Druid",
		{Class: "Paladin", Level: 0}:                               "level 0",
		{Class: "Paladin", Level: 5, Quests: Quests{{"andariel"}}}: "andariel",
		{Class: "Paladin", Level: 5, Difficulty: 3}:                "difficulty 3",
	} {
		if _, err := Budget(tb, *in); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: %v, want %q", *in, err, want)
		}
	}
}

func TestValidateRulesTwoClasses(t *testing.T) {
	tb := synth()
	for _, class := range []string{"Sorceress", "Paladin"} {
		clean := legalHero(t, tb, class, 24, "den_of_evil", "radament", "lam_esen", "izual")
		if r := Validate(tb, clean); len(r.Findings) != 0 {
			t.Fatalf("%s clean hero: %+v", class, r.Findings)
		}
		cases := []struct {
			name string
			mut  func(h *Hero)
			rule string
			sev  Severity
		}{
			{"stat +1", func(h *Hero) { h.Stats[0]++ }, "P1", Impossible},
			{"unspent stat +1", func(h *Hero) { h.UnspentStat++ }, "P1", Impossible},
			{"stat under base", func(h *Hero) { h.Stats[0]--; h.Stats[3]++ }, "P2", Impossible},
			{"skill +1", func(h *Hero) { h.SkillBlock[5]++ }, "P3", Impossible},
			{"level without points", func(h *Hero) { h.Level += 6; h.HeaderLevel += 6; h.Exp = uint32(tb.Exp.ToReach(h.Level)) }, "P3", Impossible},
			{"level without experience", func(h *Hero) { h.Level++; h.HeaderLevel++ }, "H4", Impossible},
			{"experience past the level", func(h *Hero) { h.Exp = uint32(tb.Exp.ToReach(h.Level + 1)) }, "H4", Impossible},
			{"prerequisite broken", func(h *Hero) { h.UnspentSkill += int(h.SkillBlock[0]); h.SkillBlock[0] = 0 }, "P4", Impossible},
			{"above maxlvl", func(h *Hero) { h.SkillBlock[0] += 1; h.SkillBlock[1] -= 1 }, "P4", Impossible},
			{"purse over cap", func(h *Hero) { h.Gold = PursePerLevel*h.Level + 1 }, "G1", Impossible},
			{"stash over cap", func(h *Hero) { h.Stash = StashCap + 1 }, "G1", Impossible},
			{"header level differs (S rule)", func(h *Hero) { h.HeaderLevel-- }, "H3", Unchecked},
			{"rite before 20 (U bit)", func(h *Hero) {
				h.Level, h.HeaderLevel, h.Exp = 19, 19, uint32(tb.Exp.ToReach(19))
				h.Quests[0][riteWord] = 1
			}, "Q3", Unchecked},
			{"act 5 waypoint, act 1 hero (S rule)", func(h *Hero) { h.Quests[0][actBoss[3][0]] = 0; h.Waypoints[0] = 1 << 35 }, "Q2", Unchecked},
			{"nightmare without eve (S rule)", func(h *Hero) { h.Active[0], h.Active[1] = 0, 0x80 }, "Q1", Unchecked},
			{"hardcore", func(h *Hero) { h.Flags |= d2s.FlagHardcore }, "H2", Unsupported},
			{"classic", func(h *Hero) { h.Flags &^= d2s.FlagExpansion }, "H2", Unsupported},
			{"unknown class", func(h *Hero) { h.ClassID = 5 }, "H2", Unsupported},
		}
		for _, c := range cases {
			h := clean
			c.mut(&h)
			r := Validate(tb, h)
			if !r.Has(c.rule, c.sev) {
				t.Errorf("%s %s: want %s %s, got %+v", class, c.name, c.rule, c.sev, r.Findings)
			}
		}
	}
}

// A rule whose status is S or U never emits Impossible, whatever the state.
func TestUnverifiedNeverImpossible(t *testing.T) {
	tb := synth()
	h := legalHero(t, tb, "Paladin", 10)
	h.HeaderLevel = 50
	h.Active = [3]byte{4, 4, 0x84}
	h.Waypoints = [3]uint64{1<<39 - 1, 1<<39 - 1, 1<<39 - 1}
	for d := 0; d < 3; d++ {
		h.Quests[d][riteWord] = 1
	}
	r := Validate(tb, h)
	for _, f := range r.Findings {
		if f.Status != "V" && f.Severity == Impossible {
			t.Errorf("status %s rule %s emitted impossible", f.Status, f.Rule)
		}
	}
	if r.Count(Unchecked) == 0 || len(impossibles(r)) != 0 {
		t.Errorf("%+v", r.Findings)
	}
}

// An unread Book of Skill explains one missing point: Info, never Impossible.
func TestUnreadBook(t *testing.T) {
	tb := synth()
	h := legalHero(t, tb, "Sorceress", 20, "radament") // Den of Evil is ambiguous by design (TestDenOfEvilBitZeroIsUnchecked)
	h.SkillBlock[0]--
	r := Validate(tb, h)
	if !r.Has("P3", Info) || len(impossibles(r)) != 0 {
		t.Errorf("%+v", r.Findings)
	}
}

func TestFactsMatchJSON(t *testing.T) {
	raw, err := os.ReadFile("../../data/legit/facts.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Quests []struct {
			ID          string
			QuestWord   int `json:"quest_word"`
			Act         int
			SkillPoints int `json:"skill_points"`
			StatPoints  int `json:"stat_points"`
			Life        int
			ViaItem     string `json:"via_item"`
			Tag         string
			RewardBit   string `json:"reward_bit"`
		}
		Gold []struct {
			ID    string
			Value int
			Tag   string
		}
		Gates []struct {
			ID    string
			Word  int   `json:"quest_word"`
			Level []int `json:"per_difficulty_level"`
		}
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Quests) != len(questFacts) {
		t.Fatalf("%d quests in JSON, %d in Go", len(f.Quests), len(questFacts))
	}
	for i, q := range f.Quests {
		g := questFacts[i]
		if q.ID != g.ID || q.QuestWord != g.Word || q.Act != g.Act || q.SkillPoints != g.SkillPoints || q.StatPoints != g.StatPoints || q.Life != g.Life || q.Tag != g.Status || (q.RewardBit == "U") != g.BitU || (q.ViaItem == "Book of Skill") != g.Book {
			t.Errorf("quest %d: JSON %+v, Go %+v", i, q, g)
		}
	}
	gold := map[string]int{}
	for _, g := range f.Gold {
		gold[g.ID] = g.Value
	}
	if gold["purse_per_level"] != PursePerLevel || gold["stash_cap"] != StashCap {
		t.Errorf("gold %v", gold)
	}
	if len(f.Gates) != 1 || f.Gates[0].Word != riteWord || fmt.Sprint(f.Gates[0].Level) != fmt.Sprint(RiteLevel[:]) {
		t.Errorf("gates %+v", f.Gates)
	}
}

// Den of Evil leaves bit 0 of its quest word clear after the payout on d2d: neither a paid nor an unpaid hero with
// the bit clear may be called suspicious, and the point never makes a hero impossible.
func TestDenOfEvilBitZeroIsUnchecked(t *testing.T) {
	tb := synth()
	for _, class := range []string{"Sorceress", "Paladin"} {
		paid := legalHero(t, tb, class, 24, "den_of_evil")
		paid.Quests[0][1] = 0x2000 // bit 0 clear, as d2d leaves it
		if r := Validate(tb, paid); len(r.Findings) != 0 {
			t.Errorf("%s paid, bit 0 clear: %+v", class, r.Findings)
		}
		unpaid := paid
		unpaid.SkillBlock = [30]byte{}
		pts := 23
		for i := 0; pts > 0; i++ {
			n := min(pts, 20)
			unpaid.SkillBlock[i] = byte(n)
			pts -= n
		}
		if r := Validate(tb, unpaid); len(r.Findings) != 0 {
			t.Errorf("%s unpaid, bit 0 clear: %+v", class, r.Findings)
		}
		extra := paid
		extra.UnspentSkill += 2 // one point above even the paid reading
		if r := Validate(tb, extra); len(impossibles(r)) == 0 && len(r.Findings) == 0 {
			t.Errorf("%s: an extra skill point went unnoticed", class)
		}
	}
}
