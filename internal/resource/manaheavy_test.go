package resource

import (
	"encoding/json"
	"os"
	"testing"

	"d2lod-bot/internal/d2"
)

func TestPlanForBuildManaHeavy(t *testing.T) {
	const b = "barbarian_warcry_endgame90"
	hp, mp, rv := PotionLife, PotionMana, PotionRejuv
	cases := []struct {
		d     d2.Difficulty
		lvl   int
		build string
		want  [4]Potion
	}{
		{d2.Normal, 20, b, [4]Potion{hp, hp, mp, mp}}, // review C B2: the kit asks mana in Normal, so the belt has the columns
		{d2.Normal, 40, b, [4]Potion{hp, hp, mp, rv}},
		{d2.Normal, 40, "barbarian_melee_normal30", PlanFor(d2.Barbarian, 40).Cols},
		{d2.Nightmare, 20, b, [4]Potion{hp, mp, mp, hp}},
		{d2.Nightmare, 40, b, [4]Potion{hp, mp, mp, rv}},
		{d2.Hell, 70, b, [4]Potion{rv, mp, mp, rv}},
		{d2.Hell, 70, "paladin_hammerdin_zeal_endgame90", [4]Potion{rv, mp, mp, rv}}, // SME review 2026-11-27
		{d2.Hell, 70, "paladin_normal30_v2", PlanForDiff(d2.Barbarian, 70, d2.Hell).Cols},
	}
	for _, c := range cases {
		if got := PlanForBuild(d2.Barbarian, c.lvl, c.d, c.build).Cols; got != c.want {
			t.Errorf("%v lvl %d %s: %v want %v", c.d, c.lvl, c.build, got, c.want)
		}
	}
}

func TestManaHeavyThreshold(t *testing.T) {
	in := Input{Life: 100, MaxLife: 100, Mana: 30, MaxMana: 100, Class: d2.Barbarian, Diff: d2.Nightmare, Hostiles: 3,
		Belt: Belt{MP: 4, Rows: 1}, Build: "barbarian_warcry_endgame90", Gold: 100000}
	t0 := DefaultTuning()
	if d := PotionPolicy(in, t0); d.Drink != PotionMana {
		t.Errorf("mana-heavy at 30%%: %+v", d)
	}
	in.Build = ""
	if d := PotionPolicy(in, t0); d.Drink != PotionNone {
		t.Errorf("barbarian default never drinks mana: %+v", d)
	}
}

// The Go table and the data file must agree.
func TestManaHeavyMatchesJSON(t *testing.T) {
	raw, err := os.ReadFile("../../docs/plan/data/potions-belt.json")
	if err != nil {
		t.Skip(err)
	}
	var f struct {
		M struct {
			Builds []string `json:"builds"`
			By     []struct {
				Clvl [2]int   `json:"clvl"`
				Cols []string `json:"belt_cols"`
			} `json:"by_clvl"`
		} `json:"mana_heavy_builds"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.M.Builds) != len(loadManaHeavy()) {
		t.Errorf("builds %v vs %v", f.M.Builds, loadManaHeavy())
	}
	for _, b := range f.M.Builds {
		if !ManaHeavyBuild(b) {
			t.Errorf("%s missing", b)
		}
	}
	name := map[string]Potion{"hp": PotionLife, "mp": PotionMana, "rejuv": PotionRejuv}
	for _, r := range f.M.By {
		for _, lvl := range []int{r.Clvl[0], r.Clvl[1]} {
			got := manaHeavyCols(lvl)
			for i, c := range r.Cols {
				if got[i] != name[c] {
					t.Errorf("clvl %d col %d: %v vs %s", lvl, i, got[i], c)
				}
			}
		}
	}
}

// PALMANA: the flag in the table JSON is the source; the four former Go names are still mana-heavy and the Paladin
// hammerdin table now is (probe F5).
func TestManaHeavyFromTableFlag(t *testing.T) {
	for _, b := range []string{"barbarian_warcry_endgame90", "sorceress_blizzard_endgame90", "druid_tornado_endgame90",
		"necromancer_summoner_endgame90", "paladin_hammerdin_endgame90", "paladin_hammerdin_zeal_endgame90", "sorceress_normal30", "sorceress_normal30_vit", "sorceress_normal30_str",
		"necromancer_summoner_normal30", "necromancer_leveling_normal30"} {
		if !ManaHeavyBuild(b) {
			t.Errorf("%s should be mana-heavy", b)
		}
	}
	for _, b := range []string{"", "paladin_normal30_v2", "amazon_multishot_endgame90", "lightning_chain_v3"} {
		if ManaHeavyBuild(b) {
			t.Errorf("%q must not be mana-heavy", b)
		}
	}
	if n := len(loadManaHeavy()); n != 11 {
		t.Errorf("%d mana-heavy builds, want 11", n)
	}
}

// Review 8 C8: the mana need comes from the build in every difficulty, for two classes; a table without the flag
// keeps the class value.
func TestManaNeedForHonoursTheFlagInNormal(t *testing.T) {
	for _, tc := range []struct {
		class d2.Class
		build string
		want  int
	}{
		{d2.Paladin, "paladin_hammerdin_endgame90", 2},
		{d2.Barbarian, "barbarian_warcry_endgame90", 2},
		{d2.Paladin, "paladin-normal30-v2", ManaNeed(d2.Paladin)},
		{d2.Barbarian, "", ManaNeed(d2.Barbarian)},
		{d2.Sorceress, "", ManaNeed(d2.Sorceress)},
	} {
		if got := ManaNeedFor(tc.class, tc.build); got != tc.want {
			t.Errorf("%v %q: need %d, want %d", tc.class, tc.build, got, tc.want)
		}
		in := Input{Class: tc.class, Build: tc.build, Diff: d2.Normal}
		in.Level = 30 // past every manaFromClvl gate
		if in.manaNeed() != tc.want {
			t.Errorf("%v %q in Normal: need %d, want %d", tc.class, tc.build, in.manaNeed(), tc.want)
		}
	}
}

// PALDIFFS: a table with belt_mana_from_clvl gets hp hp mp mp from that level in every difficulty, under both of its
// names, without being mana-heavy; other tables and other classes keep the class plan. Two builds: Paladin v2 and Sorceress.
func TestBeltManaFromClvl(t *testing.T) {
	hp, mp := PotionLife, PotionMana
	for _, b := range []string{"paladin-normal30-v2", "paladin_normal30_v2"} {
		if ManaHeavyBuild(b) {
			t.Errorf("%s must not be mana-heavy", b)
		}
		// belt4: 4 healing columns until the mana columns start (the route guard and kit gate count 4 healing potions)
		for _, lv := range []int{1, 12, 18, 22} {
			if got := PlanForBuild(d2.Paladin, lv, d2.Normal, b).Cols; got != [4]Potion{hp, hp, hp, hp} {
				t.Errorf("%s clvl %d: %v", b, lv, got)
			}
		}
		if got := PlanForBuild(d2.Paladin, 23, d2.Normal, b).Cols; got != [4]Potion{hp, hp, mp, mp} {
			t.Errorf("%s clvl 23: %v", b, got)
		}
		if got := PlanForBuild(d2.Paladin, 30, d2.Normal, b).Cols; got != [4]Potion{hp, hp, mp, mp} {
			t.Errorf("%s clvl 30: %v", b, got)
		}
	}
	// the other Paladin table and the Sorceress (class plan, hp hp mp mp) are unchanged by belt_healing_cols
	if got := PlanForBuild(d2.Sorceress, 10, d2.Normal, "sorceress_normal30").Cols; got != PlanFor(d2.Sorceress, 10).Cols {
		t.Errorf("sorceress plan changed: %v", got)
	}
	for _, lv := range []int{5, 22, 23, 31, 45} {
		if got, want := PlanForBuild(d2.Sorceress, lv, d2.Normal, "").Cols, PlanFor(d2.Sorceress, lv).Cols; got != want {
			t.Errorf("sorceress clvl %d: %v want %v", lv, got, want)
		}
	}
	// the Sorceress table has no such field: its plan is the class plan (the build is mana-heavy anyway)
	if got := PlanForBuild(d2.Paladin, 20, d2.Normal, "paladin-normal30").Cols; got != PlanFor(d2.Paladin, 20).Cols {
		t.Errorf("legacy paladin table: %v", got)
	}
	if got := PlanForBuild(d2.Sorceress, 17, d2.Normal, "sorceress_normal30").Cols; got != [4]Potion{hp, hp, mp, mp} {
		t.Errorf("sorceress clvl 17: %v", got)
	}
}

// The data file's by_clvl block agrees with the code for a Paladin on the v2 table at both ends of the split.
func TestPotionsBeltSplitMatchesCode(t *testing.T) {
	raw, err := os.ReadFile("../../docs/plan/data/potions-belt.json")
	if err != nil {
		t.Skip(err)
	}
	var f struct {
		By []struct {
			Clvl [2]int   `json:"clvl"`
			Cols []string `json:"belt_cols"`
		} `json:"by_clvl"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	name := map[string]Potion{"hp": PotionLife, "mp": PotionMana, "rejuv": PotionRejuv}
	found := false
	for _, r := range f.By {
		if r.Clvl != [2]int{23, 30} {
			continue
		}
		found = true
		for i, c := range r.Cols {
			if got := PlanForBuild(d2.Paladin, 23, d2.Normal, "paladin-normal30-v2").Cols[i]; got != name[c] {
				t.Errorf("col %d: code %v, json %s", i, got, c)
			}
		}
	}
	if !found {
		t.Error("by_clvl has no [23,30] row")
	}
}
