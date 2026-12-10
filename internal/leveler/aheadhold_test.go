package leveler

import "testing"

// skills.txt reqlevel by tier (V skills.txt 1.14d, the 1/6/12/18/24/30 tiers) for the skills the fresh Sorceress and
// Paladin tables name; an unknown name fails the test so the map grows with the tables.
var aheadReqLevel = map[string]int{
	"Fire Bolt": 1, "Warmth": 1, "Charged Bolt": 1, "Ice Bolt": 1, "Frozen Armor": 1,
	"Inferno": 6, "Static Field": 6, "Telekinesis": 6, "Frost Nova": 6, "Ice Blast": 6,
	"Fire Ball": 12, "Blaze": 12, "Nova": 12, "Lightning": 12, "Shiver Armor": 12,
	"Fire Wall": 18, "Enchant": 18, "Teleport": 18, "Chain Lightning": 18, "Glacial Spike": 18,
	"Meteor": 24, "Thunder Storm": 24, "Energy Shield": 24, "Blizzard": 24, "Chilling Armor": 24,
	"Fire Mastery": 30, "Hydra": 30, "Lightning Mastery": 30, "Frozen Orb": 30, "Cold Mastery": 30,
	"Sacrifice": 1, "Smite": 1, "Might": 1, "Prayer": 1, "Resist Fire": 1,
	"Holy Bolt": 6, "Holy Fire": 6, "Thorns": 6, "Defiance": 6, "Resist Cold": 6,
	"Zeal": 12, "Charge": 12, "Blessed Aim": 12, "Resist Lightning": 12, "Cleansing": 12,
	"Vengeance": 18, "Blessed Hammer": 18, "Concentration": 18, "Holy Freeze": 18, "Vigor": 18,
	"Conversion": 24, "Holy Shield": 24, "Holy Shock": 24, "Sanctuary": 24, "Meditation": 24,
	"Fist of the Heavens": 30, "Fanaticism": 30, "Conviction": 30, "Redemption": 30, "Salvation": 30,
}

// A hero one skill point ahead of its table (the Sorceress starts with Fire Bolt 1, which the table does not count)
// must not spend the spare point on a skill from a later row while the next row's skill waits for its level: it
// keeps the point (seed 2710: Telekinesis at clvl 11, then the legacy Charged Bolt table). Two classes.
func TestAheadPointWaitsForTheNextRow(t *testing.T) {
	rule := func(t *testing.T) Rule {
		return func(name string, level int, _ map[string]int) bool {
			rq, ok := aheadReqLevel[name]
			if !ok {
				t.Fatalf("add %q to aheadReqLevel", name)
			}
			return rq <= level
		}
	}
	for _, name := range []string{SorceressFireBall, PaladinV2} {
		b, err := LoadBuild(name, "")
		if err != nil {
			t.Fatal(err)
		}
		r := rule(t)
		for L := 3; L <= 24; L++ {
			owned := map[string]int{}
			quest, grant := 0, 0
			var order []struct {
				skill string
				clvl  int
			}
			for _, row := range b.Rows {
				for _, sp := range row.Skills {
					for i := 0; i < sp.Points; i++ {
						switch {
						case row.Clvl < L:
							owned[sp.Skill]++
							if sp.Quest != "" {
								quest++
							}
						case sp.Quest == "":
							if row.Clvl == L {
								grant++
							}
							order = append(order, struct {
								skill string
								clvl  int
							}{sp.Skill, row.Clvl})
						}
					}
				}
			}
			if grant == 0 || len(b.Rows) == 0 || len(b.Rows[0].Skills) == 0 {
				continue
			}
			first := b.Rows[0].Skills[0].Skill
			owned[first]++ // the point ahead
			// what the hero may buy: the table order after the owned points, up to the first future entry the game refuses
			left := map[string]int{first: 1} // the rows before L used the rest of what the hero owns
			allowed := map[string]int{}
			for _, e := range order {
				if left[e.skill] > 0 {
					left[e.skill]--
					continue
				}
				if e.clvl > L && !r(e.skill, L, nil) {
					break
				}
				allowed[e.skill]++
			}
			h := Have{Level: L, Skills: owned, SkillPts: grant, QuestPts: quest}
			bought := map[string]int{}
			for _, a := range b.Plan(h, r, nil) {
				if a.Kind == KindSkill && !a.Prereq {
					bought[a.Skill]++
				}
			}
			for s, n := range bought {
				if n > allowed[s] {
					t.Errorf("%s clvl %d (one point ahead in %s): bought %s x%d, the table allows %d before the next row's level (bought %v)", name, L, first, s, n, allowed[s], bought)
				}
			}
		}
	}
	// The seed 2710 case by hand: clvl 11, Fire Bolt 10 (start point + 9), Static Field 1, one point to spend.
	b, err := LoadBuild(SorceressFireBall, "")
	if err != nil {
		t.Fatal(err)
	}
	r := rule(t)
	h := Have{Level: 11, Skills: map[string]int{"Fire Bolt": 10, "Static Field": 1}, SkillPts: 1, QuestPts: 1}
	for _, a := range b.Plan(h, r, nil) {
		if a.Kind == KindSkill {
			t.Errorf("clvl 11: bought %s, want the point kept for Fire Ball at clvl 12", a.Skill)
		}
	}
	h = Have{Level: 12, Skills: map[string]int{"Fire Bolt": 10, "Static Field": 1}, SkillPts: 2, QuestPts: 1}
	got := map[string]int{}
	for _, a := range b.Plan(h, r, nil) {
		if a.Kind == KindSkill {
			got[a.Skill]++
		}
	}
	if got["Fire Ball"] != 2 || len(got) != 1 {
		t.Errorf("clvl 12 with the kept point: bought %v, want Fire Ball x2", got)
	}
}
