package plandata

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// Card act2floors: the Act 2 floors live in three homes. The bot reads admission.json (floors, via internal/admit) and
// levelplan-normal.json (the Paladin's plan slices, via bot/plan.go); act2plan.json is read only by reachcheck and the
// sweep generator; data/questboard/act2.json legacyFloor is display (board words, LevelsToGo). These tests pin what each
// reader resolves today, so a change to any home is deliberate, and name the conflicts that remain open.

// effectiveFloors is what Rows.MayEnter enforces for an area: every road row naming it must pass, so the floor is the
// largest level and life over those rows (V internal/admit/admit.go MayEnter, first failing row refuses).
func effectiveFloors(roads []admRoad, area int, arch string) (lvl, life int) {
	for _, r := range roads {
		for _, a := range r.Areas {
			if a == area {
				lvl, life = max(lvl, r.MinLevel[arch]), max(life, r.MinMaxLife[arch])
			}
		}
	}
	return
}

// act2Golden is the resolved admission floor of every Act 2 area with a road row: "area:level/life" per archetype.
var act2Golden = map[string]string{
	"melee":  "5:7/180 10:7/180 32:18/210 33:18/210 34:18/210 35:18/210 36:18/210 37:18/210 47:14/120 48:14/120 49:14/120 52:20/160 53:20/160 54:20/160 56:20/160 57:20/160 58:18/180 60:20/160 61:18/180 62:20/160 63:20/160 64:20/160 65:19/200 66:24/220 67:24/220 68:24/220 69:24/220 70:24/220 71:24/220 72:24/220 73:24/220 74:20/220",
	"caster": "5:8/100 10:8/100 32:20/210 33:20/210 34:20/210 35:20/210 36:20/210 37:20/210 47:16/130 48:16/130 49:16/130 52:22/90 53:22/90 54:22/90 56:22/90 57:22/90 58:20/100 60:22/90 61:20/100 62:22/90 63:22/90 64:22/90 65:21/120 66:26/150 67:26/150 68:26/150 69:26/150 70:26/150 71:26/150 72:26/150 73:26/220 74:22/150",
}

func TestAct2AdmissionFloorsGolden(t *testing.T) {
	roads := loadRoads(t)
	for arch, want := range act2Golden {
		var got []string
		seen := map[int]bool{}
		for _, r := range roads {
			for _, a := range r.Areas {
				seen[a] = true
			}
		}
		ids := make([]int, 0, len(seen))
		for a := range seen {
			ids = append(ids, a)
		}
		sort.Ints(ids)
		for _, a := range ids {
			l, life := effectiveFloors(roads, a, arch)
			got = append(got, fmt.Sprintf("%d:%d/%d", a, l, life))
		}
		if g := strings.Join(got, " "); g != want {
			t.Errorf("%s admission floors changed:\n got %s\nwant %s", arch, g, want)
		}
	}
	// Duriel: the tombs row (caster life 150) and the lair row (220) both name area 73; the bot enforces 220.
	if _, life := effectiveFloors(roads, 73, "caster"); life != 220 {
		t.Errorf("Duriel's Lair caster life floor %d, want 220", life)
	}
}

// act2PlanGolden pins the act2plan.json slices (entry-exit/life) per class; reachcheck and the sweep read them, the bot does not.
var act2PlanGolden = map[string]string{
	"melee": "dry_hills 15-20/0 far_oasis 17-21/0 lost_city 19-23/0 halls_of_the_dead 20-24/160 claw_viper_temple 21-25/180 ancient_tunnels 22-27/200 arcane_sanctuary 24-29/220 tal_rasha_tombs 24-30/220",
	"sorc":  "dry_hills 15-20/0 far_oasis 17-21/0 lost_city 19-23/0 halls_of_the_dead 22-24/90 claw_viper_temple 23-25/100 ancient_tunnels 24-27/120 arcane_sanctuary 26-29/150 tal_rasha_tombs 26-30/150",
	"druid": "dry_hills 15-20/0 far_oasis 17-21/0 lost_city 19-23/0 halls_of_the_dead 22-24/190 claw_viper_temple 23-25/200 ancient_tunnels 24-27/210 arcane_sanctuary 26-29/220 tal_rasha_tombs 26-30/230",
}

func TestAct2PlanSlicesGolden(t *testing.T) {
	p, err := LoadAct2Plan()
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]string{"paladin": "melee", "barbarian": "melee", "amazon": "melee", "assassin": "melee", "sorceress": "sorc", "necromancer": "sorc", "druid": "druid"}
	for name, c := range p.Classes {
		g, ok := group[name]
		if !ok {
			t.Fatalf("class %q has no golden group", name)
		}
		var got []string
		for _, s := range c.Slices {
			got = append(got, fmt.Sprintf("%s %d-%d/%d", s.ID, s.Entry, s.Exit, s.MinMaxLife))
		}
		if s := strings.Join(got, " "); s != act2PlanGolden[g] {
			t.Errorf("%s act2plan slices changed:\n got %s\nwant %s", name, s, act2PlanGolden[g])
		}
	}
}

// TestAct2LifeRowsFollowAdmission: the plan's life rows equal the admission floor of the slice's areas for every class
// except the known conflict (the Druid rows are melee-sized, see act2floorsConflicts).
func TestAct2LifeRowsFollowAdmission(t *testing.T) {
	p, _ := LoadAct2Plan()
	roads := loadRoads(t)
	for name, c := range p.Classes {
		for _, s := range c.Slices {
			if s.MinMaxLife == 0 {
				continue
			}
			want := 0
			for _, a := range s.Areas {
				_, life := effectiveFloors(roads, a, c.Archetype)
				want = max(want, life)
			}
			if name == "druid" {
				if s.MinMaxLife <= want {
					t.Errorf("druid %s: life %d no longer above the admission %d; drop it from the known conflicts", s.ID, s.MinMaxLife, want)
				}
				continue
			}
			if s.MinMaxLife != want {
				t.Errorf("%s %s: act2plan life %d, admission %d", name, s.ID, s.MinMaxLife, want)
			}
		}
	}
}

// levelplanAct2Golden pins the Paladin's Act 2 slices in levelplan-normal.json (the file the bot reads); the Sorceress has
// none and keeps the progression rows.
const levelplanAct2Golden = "rocky_dry_hills 16-24 far_oasis 17-25 lost_city 19-26 claw_viper_temple 21-27 ancient_tunnels 22-28"

func TestLevelplanPaladinAct2Golden(t *testing.T) {
	b, err := FS.ReadFile("levelplan-normal.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Classes map[string]struct {
			Slices []struct {
				ID          string `json:"id"`
				Areas       []int  `json:"areas"`
				Entry, Exit int
			} `json:"slices"`
		} `json:"classes"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"paladin", "sorceress"} {
		var got []string
		for _, s := range f.Classes[class].Slices {
			for _, a := range s.Areas {
				if a > 40 && a < 75 {
					got = append(got, fmt.Sprintf("%s %d-%d", s.ID, s.Entry, s.Exit))
					break
				}
			}
		}
		want := levelplanAct2Golden
		if class == "sorceress" {
			want = ""
		}
		if g := strings.Join(got, " "); g != want {
			t.Errorf("%s levelplan-normal Act 2 slices changed:\n got %q\nwant %q", class, g, want)
		}
	}
}

// TestQuestboardLegacyFloorsAct2 pins the display floors of the Act 2 quests against the admission rows they cite.
func TestQuestboardLegacyFloorsAct2(t *testing.T) {
	b, err := os.ReadFile("../../data/questboard/act2.json")
	if err != nil {
		t.Skip("data/questboard not present")
	}
	var f struct {
		Quests []struct {
			ID     string         `json:"id"`
			Legacy map[string]int `json:"legacyFloor"`
		} `json:"quests"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	roads := loadRoads(t)
	// quest -> area its floor is displayed for; "" area = no road row cites it (known conflict)
	for q, area := range map[string]int{"tainted_sun": 58, "arcane_sanctuary": 74, "seven_tombs": 73} {
		found := false
		for _, qq := range f.Quests {
			if qq.ID != q {
				continue
			}
			found = true
			for fam, arch := range map[string]string{"melee": "melee", "caster": "caster"} {
				if want, _ := effectiveFloors(roads, area, arch); qq.Legacy[fam] != want {
					t.Errorf("quest %s %s legacyFloor %d, admission area %d level floor %d", q, fam, qq.Legacy[fam], area, want)
				}
			}
		}
		if !found {
			t.Errorf("quest %s missing in data/questboard/act2.json", q)
		}
	}
}
