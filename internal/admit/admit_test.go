package admit

import "testing"

const (
	bloodMoor  = 2
	stonyField = 4
	darkWood   = 5
	den        = 8
	caveL1     = 9
	rogueCamp  = 1
)

// hero is a Normal clvl 12 hero standing in the camp with a full kit; tests change one thing at a time.
func hero(arch string) View {
	return View{
		Archetype: arch, Normal: true, Level: 12, Life: 176, MaxLife: 176, Healing: 6, HasTP: true, Gold: 500,
		InTown: true, Area: rogueCamp, FirstField: bloodMoor, PotionGold: 50, TPGold: 100,
		IsTown: func(a int) bool { return a == rogueCamp },
		MLvl:   func(a int) int { return map[int]int{bloodMoor: 2, stonyField: 6, darkWood: 7, den: 3, caveL1: 3}[a] },
		Knobs:  map[string]int{"campaign.denMinLevelMelee": 3, "campaign.denMinLevelCaster": 5},
	}
}

func mustRows(t *testing.T) Rows {
	t.Helper()
	r, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestMayEnterTable(t *testing.T) {
	r := mustRows(t)
	cases := []struct {
		name   string
		arch   string
		tweak  func(*View)
		area   int
		p      Purpose
		refuse bool
		need   string
		row    string
	}{
		{"full kit melee field", "melee", nil, stonyField, Level, false, "", ""},
		{"full kit caster field", "caster", nil, stonyField, Level, false, "", ""},
		// Questy 2026-11-26: lean hero (no scroll, potions 0 of 4) entering Stony Field
		{"questy lean no potions melee", "melee", func(v *View) { v.HasTP, v.Healing, v.InTown, v.Area = false, 0, false, bloodMoor }, stonyField, Level, true, NeedPotions, "kit-floor"},
		{"questy lean no potions caster", "caster", func(v *View) { v.HasTP, v.Healing, v.InTown, v.Area = false, 0, false, bloodMoor }, stonyField, Level, true, NeedPotions, "kit-floor"},
		{"poverty monster level", "melee", func(v *View) { v.Healing, v.Level, v.FirstField = 0, 8, stonyField }, stonyField, Level, true, NeedPotions, "poverty"},
		// potions 0/4 with a scroll: the kit floor holds the first field only
		{"potions 0 with scroll melee", "melee", func(v *View) { v.Healing, v.Level = 0, 8 }, stonyField, Farm, true, NeedPotions, "poverty"},
		{"potions 3 level 11 kit floor not poverty", "melee", func(v *View) { v.Healing, v.Level = 3, 11 }, stonyField, Farm, true, NeedPotions, "kit-floor"},
		{"potions 2 with scroll caster first field ok", "caster", func(v *View) { v.Healing, v.Level = 2, 9 }, bloodMoor, Farm, false, "", ""},
		{"potions 2 with scroll caster stony", "caster", func(v *View) { v.Healing, v.Level = 2, 9 }, stonyField, Farm, true, NeedPotions, "kit-floor"},
		// 90/176 life, no portal, 3 potions entering a field from a field
		{"life 90 of 176 lean melee", "melee", func(v *View) { v.HasTP, v.Healing, v.Life, v.InTown, v.Area = false, 3, 90, false, stonyField }, bloodMoor, Level, true, NeedNotReady, "lean"},
		{"life 90 of 176 with portal", "melee", func(v *View) { v.Life, v.InTown, v.Area = 90, false, bloodMoor }, stonyField, Level, false, "", ""},
		{"life 120 of 176 lean ok", "caster", func(v *View) { v.HasTP, v.Healing, v.Life, v.InTown, v.Area = false, 3, 120, false, stonyField }, bloodMoor, Level, false, "", ""},
		// Dark Wood life floor 180 (melee), none for a caster (card upfloor)
		{"dark wood melee life 176", "melee", nil, darkWood, QuestWalk, true, NeedTooWeak, "underground_passage"},
		{"dark wood melee life 185", "melee", func(v *View) { v.MaxLife = 185 }, darkWood, QuestWalk, false, "", ""},
		{"dark wood caster life 176", "caster", nil, darkWood, QuestWalk, false, "", ""},
		{"dark wood caster life 50 passes", "caster", func(v *View) { v.MaxLife = 50 }, darkWood, QuestWalk, false, "", ""},
		{"dark wood melee level 6", "melee", func(v *View) { v.Level, v.MaxLife = 6, 300 }, darkWood, QuestWalk, true, NeedTooWeak, "underground_passage"},
		{"dark wood caster level 7", "caster", func(v *View) { v.Level = 7 }, 10, QuestWalk, true, NeedTooWeak, "underground_passage"},
		{"dark wood one potion", "caster", func(v *View) { v.Healing = 1 }, darkWood, QuestWalk, true, NeedPotions, "underground_passage"},
		{"dark wood no scroll", "caster", func(v *View) { v.HasTP = false }, darkWood, QuestWalk, true, NeedPotions, "underground_passage"},
		// corpse run, owner try anyway, other difficulty, trip home: exempt
		{"corpse run exempt", "melee", func(v *View) { v.Healing, v.HasTP = 0, false }, darkWood, CorpseRun, false, "", ""},
		{"try anyway", "caster", func(v *View) { v.Healing, v.HasTP, v.Try = 0, false, true }, darkWood, QuestWalk, false, "", ""},
		{"nightmare unruled", "melee", func(v *View) { v.Normal, v.Healing = false, 0 }, darkWood, Level, false, "", ""},
		{"trip home", "melee", func(v *View) { v.Healing = 0 }, rogueCamp, Trip, false, "", ""},
		{"town target", "melee", func(v *View) { v.Healing = 0 }, rogueCamp, Level, false, "", ""},
		// knob floor: the Den
		{"den melee 3", "melee", func(v *View) { v.Level = 2 }, den, QuestWalk, true, NeedTooWeak, "den_of_evil"},
		{"den caster clvl 4", "caster", func(v *View) { v.Level = 4 }, den, QuestWalk, true, NeedTooWeak, "den_of_evil"},
		{"den caster clvl 5", "caster", func(v *View) { v.Level = 5 }, den, QuestWalk, false, "", ""},
		{"den without knob value", "caster", func(v *View) { v.Level, v.Knobs = 1, nil }, den, QuestWalk, false, "", ""},
		// legacy provider
		{"legacy judge refuses", "melee", func(v *View) { v.Legacy = func(a int) string { return "level 20 needed for the Barracks" } }, 28, Level, true, NeedRoute, "legacy"},
		{"legacy judge open", "melee", func(v *View) { v.Legacy = func(int) string { return "" } }, 28, Level, false, "", ""},
		{"standing in the area not asked", "melee", func(v *View) { v.Healing, v.Area, v.InTown = 0, stonyField, false; v.Level = 7 }, stonyField, Farm, false, "", ""},
	}
	for _, c := range cases {
		v := hero(c.arch)
		if c.tweak != nil {
			c.tweak(&v)
		}
		got := r.MayEnter(v, c.area, c.p)
		if got.Refused != c.refuse || got.Need != c.need || got.Row != c.row {
			t.Errorf("%s: got %+v, want refused=%v need=%q row=%q", c.name, got, c.refuse, c.need, c.row)
		}
		if got.Refused && (got.Wake == "" || got.Why == "") {
			t.Errorf("%s: a refusal names its wake and why: %+v", c.name, got)
		}
	}
}

func TestMayLeaveTownTable(t *testing.T) {
	r := mustRows(t)
	cases := []struct {
		name   string
		arch   string
		tweak  func(*View)
		p      Purpose
		refuse bool
		need   string
		kit    bool
	}{
		{"full kit quest walk", "melee", nil, QuestWalk, false, "", false},
		{"zero potions rich purse", "caster", func(v *View) { v.Healing = 0 }, QuestWalk, true, NeedPotions, true},
		{"zero potions poor purse", "melee", func(v *View) { v.Healing, v.Gold = 0, 7 }, QuestWalk, true, NeedGoldFarm, false},
		{"no scroll rich", "caster", func(v *View) { v.HasTP = false }, QuestWalk, true, NeedPotions, true},
		{"no scroll poor", "melee", func(v *View) { v.HasTP, v.Gold = false, 10 }, QuestWalk, true, NeedGoldFarm, false},
		{"above the quest walk band", "melee", func(v *View) { v.Level, v.Healing = 15, 0 }, QuestWalk, false, "", false},
		{"below the quest walk band", "caster", func(v *View) { v.Level, v.Healing = 4, 0 }, QuestWalk, false, "", false},
		{"farm needs no quest kit", "melee", func(v *View) { v.Healing = 0 }, Farm, false, "", false},
		{"lean hurt leaves", "melee", func(v *View) { v.HasTP, v.Healing, v.Life = false, 3, 90 }, Level, true, NeedNotReady, false},
		{"lean healthy leaves", "caster", func(v *View) { v.HasTP, v.Healing, v.Life = false, 3, 150 }, Level, false, "", false},
		{"hurt with portal leaves", "melee", func(v *View) { v.Life = 90 }, Level, false, "", false},
		{"corpse run hurt lean", "melee", func(v *View) { v.HasTP, v.Healing, v.Life = false, 0, 20 }, CorpseRun, false, "", false},
		{"try anyway", "caster", func(v *View) { v.Healing, v.Try = 0, true }, QuestWalk, false, "", false},
	}
	for _, c := range cases {
		v := hero(c.arch)
		if c.tweak != nil {
			c.tweak(&v)
		}
		got := r.MayLeaveTown(v, c.p)
		if got.Refused != c.refuse || got.Need != c.need || got.KitOnly != c.kit {
			t.Errorf("%s: got %+v, want refused=%v need=%q kitOnly=%v", c.name, got, c.refuse, c.need, c.kit)
		}
	}
}

// The package-level functions read the embedded rows and agree with them.
func TestEmbeddedWrappers(t *testing.T) {
	v := hero("melee")
	v.Healing = 0
	if got, err := MayLeaveTown(v, QuestWalk); err != nil || !got.Refused {
		t.Fatalf("MayLeaveTown: %+v %v", got, err)
	}
	if got, err := MayEnter(hero("caster"), stonyField, Level); err != nil || got.Refused {
		t.Fatalf("MayEnter: %+v %v", got, err)
	}
}

// Every need the package emits has a wake, and the rows are sane (a row without an area never matches).
func TestRowsSane(t *testing.T) {
	r := mustRows(t)
	for _, n := range []string{NeedPotions, NeedGoldFarm, NeedTooWeak, NeedRoute, NeedNotReady} {
		if Wake[n] == "" {
			t.Errorf("need %s has no wake", n)
		}
	}
	for _, rd := range r.Roads {
		if len(rd.Areas) == 0 || rd.ID == "" {
			t.Errorf("road %+v needs id and areas", rd)
		}
		for _, arch := range []string{"melee", "caster"} {
			if rd.MinLevel[arch] == 0 {
				t.Errorf("road %s has no level floor for %s", rd.ID, arch)
			}
		}
	}
}

// The kit floor tiers (Questy 2026-11-26 poverty deadlock): two potions open the first two fields and areas far below the hero;
// below two potions the first field only; the first field is always open.
func TestKitFloorTiers(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	k := rs.KitFloor
	fields := []int{2, 3, 4}
	ml := func(a int) int { return map[int]int{2: 1, 3: 3, 4: 5, 9: 3, 5: 8}[a] }
	for _, c := range []struct {
		healing, level, area int
		want                 bool
	}{
		{0, 13, 2, true}, {1, 13, 3, false}, {2, 13, 3, true}, {2, 13, 4, true}, {2, 13, 9, true}, {2, 13, 5, false},
		{2, 9, 9, false},                                                                           // below farFromLevel the far rule is off
		{1, 14, 4, true}, {0, 16, 3, true}, {1, 14, 5, false}, {1, 17, 5, true}, {1, 13, 4, false}, // earnedpicker: a thin kit opens areas 8 levels under the hero from clvl 14
	} {
		if got := k.Open(c.healing, c.level, c.area, fields, ml); got != c.want {
			t.Errorf("potions %d clvl %d area %d: open %v, want %v", c.healing, c.level, c.area, got, c.want)
		}
	}
}

// Necromancer SME rows (card necrofloors, S): a caster needs 130 max life for the sewers and 220 for Duriel's lair. The rows
// are archetype data: the caster values hold for any caster, and the melee archetype has no sewers life rule (its numbers are unchanged).
func TestCasterLifeFloorsSewersAndDuriel(t *testing.T) {
	r := mustRows(t)
	const (
		sewers = 47
		duriel = 73
	)
	deep := func(arch string, level, maxLife int) View {
		v := hero(arch)
		v.Level, v.MaxLife, v.Life, v.InTown, v.Area = level, maxLife, maxLife, false, 40
		return v
	}
	for _, c := range []struct {
		name    string
		arch    string
		level   int
		maxLife int
		area    int
		refuse  bool
		row     string
	}{
		{"caster sewers 129 life", "caster", 16, 129, sewers, true, "act2_sewers"},
		{"caster sewers 130 life", "caster", 16, 130, sewers, false, ""},
		{"melee sewers 129 life has no life rule", "melee", 14, 129, sewers, false, ""},
		{"caster duriel 219 life", "caster", 26, 219, duriel, true, "act2_duriel_lair"},
		{"caster duriel 220 life", "caster", 26, 220, duriel, false, ""},
		{"caster tomb 150 life stays open", "caster", 26, 150, 66, false, ""},
		{"melee duriel 219 life", "melee", 24, 219, duriel, true, "act2_tombs"},
		{"melee duriel 220 life", "melee", 24, 220, duriel, false, ""},
	} {
		got := r.MayEnter(deep(c.arch, c.level, c.maxLife), c.area, Level)
		if got.Refused != c.refuse || got.Row != c.row {
			t.Errorf("%s: refused=%v row=%q, want refused=%v row=%q (%s)", c.name, got.Refused, got.Row, c.refuse, c.row, got.Why)
		}
	}
}

// The Act 2 quest dungeons the walks enter all have a road row with a level and a life floor, and the arrival row lists them
// (card act2temple). A hero below the floor is refused with a level need, not walked into the temple.
func TestAct2QuestDungeonRoadsAndArrival(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []int{47, 56, 58, 61, 62, 52} {
		for _, arch := range []string{"melee", "caster"} {
			v := View{Archetype: arch, Normal: true, Level: 5, Healing: 4, HasTP: true, Life: 500, MaxLife: 500}
			if got := rs.MayEnter(v, a, QuestWalk); !got.Refused || got.Need != NeedTooWeak {
				t.Errorf("area %d %s clvl 5: %+v, want too_weak", a, arch, got)
			}
			v.Level = 30
			v.MaxLife = 20
			if got := rs.MayEnter(v, a, QuestWalk); !got.Refused || got.Need != NeedTooWeak {
				t.Errorf("area %d %s life 20: %+v, want too_weak", a, arch, got)
			}
			v.MaxLife = 600
			if got := rs.MayEnter(v, a, QuestWalk); got.Refused {
				t.Errorf("area %d %s strong hero refused: %+v", a, arch, got)
			}
		}
	}
	for _, a := range []int{56, 57, 58, 60, 61, 62, 63, 64} {
		if _, ok := rs.ArrivalFor(a); !ok {
			t.Errorf("area %d has no arrival row", a)
		}
	}
	if _, ok := rs.ArrivalFor(41); ok {
		t.Error("an open field has an arrival row")
	}
}

// Review 14 H3: the on-road kit skip does not reach the boss or chest level of the road (Radament 49, Halls of the
// Dead 3, Fangskin 61, Coldworm 64). The levels come from the quest handler rows, not from a list here.
func TestOnRoadKitSkipStopsAtTheObjectiveLevel(t *testing.T) {
	rs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	rs.KitFloor.PotionsBelow = 0 // the road rows alone (the general kit floor has its own tests)
	for _, c := range []struct{ from, boss int }{{48, 49}, {57, 60}, {58, 61}, {63, 64}} {
		for _, arch := range []string{"melee", "caster"} {
			v := View{Archetype: arch, Normal: true, Level: 40, Life: 900, MaxLife: 900, Area: c.from, Healing: 0, HasTP: true}
			if got := rs.MayEnter(v, c.boss, Boss); !got.Refused || got.Need != NeedPotions || !got.KitOnly {
				t.Errorf("%s %d->%d potionless with a portal: %+v, want a kit-only refusal", arch, c.from, c.boss, got)
			}
			v.HasTP = false
			if got := rs.MayEnter(v, c.boss, Boss); !got.Refused || got.KitOnly {
				t.Errorf("%s %d->%d potionless without a portal: %+v, want a hold (no trip)", arch, c.from, c.boss, got)
			}
			v.Healing = 2 // the lab case of 2026-11-28 stays open: potions in hand, no portal
			if got := rs.MayEnter(v, c.boss, Boss); got.Refused {
				t.Errorf("%s %d->%d with potions, no portal: %+v, want allow", arch, c.from, c.boss, got)
			}
			v.Healing, v.Area = 0, c.boss // already inside: the trip rules decide
			if got := rs.MayEnter(v, c.boss, Boss); got.Refused {
				t.Errorf("%s standing in %d: %+v, want allow", arch, c.boss, got)
			}
		}
	}
	// an approach level of the same road is still entered with a thinned kit
	v := View{Archetype: "melee", Normal: true, Level: 40, Life: 900, MaxLife: 900, Area: 62, Healing: 0}
	if got := rs.MayEnter(v, 63, Boss); got.Refused {
		t.Errorf("62->63 on the road: %+v, want allow", got)
	}
}

// Treatment route.roadFloorsOff (gates synthesis 2026-12-08 items 1 and 5): over every shipped road and both archetypes the
// default View (NoRoadFloors false) refuses on level or life exactly as the original rule, and the treatment never refuses on
// either floor (the kit still refuses). The default half is the zero-diff proof: it recomputes the old floor from the rows.
func TestRoadFloorsOffTreatment(t *testing.T) {
	r := mustRows(t)
	for _, rd := range r.Roads {
		for _, arch := range []string{"melee", "caster"} {
			for _, lvl := range []int{1, 7, 8, 12, 20, 26, 40} {
				for _, life := range []int{50, 100, 180, 400, 1500} {
					v := hero(arch)
					v.Level, v.MaxLife, v.Life = lvl, life, life
					v.Area = rogueCamp
					area := rd.Areas[0]
					got := r.MayEnter(v, area, Level)
					weak := false
					for _, x := range r.Roads {
						if !r.has(x.Areas, area) {
							continue
						}
						if m := x.MinLevel[arch]; m > 0 && lvl < m {
							weak = true
						}
						if m := x.MinMaxLife[arch]; m > 0 && life < m {
							weak = true
						}
					}
					if weak && (!got.Refused || got.Need != NeedTooWeak) {
						t.Errorf("default %s %s clvl %d life %d: %+v, want too_weak", rd.ID, arch, lvl, life, got)
					}
					v.NoRoadFloors = true
					if off := r.MayEnter(v, area, Level); off.Need == NeedTooWeak && off.Row == rd.ID {
						t.Errorf("treatment %s %s clvl %d life %d still refused on a floor: %+v", rd.ID, arch, lvl, life, off)
					}
					v.Healing = 0
					if k := r.MayEnter(v, area, Level); !k.Refused || k.Need != NeedPotions {
						t.Errorf("treatment %s %s: the kit must still refuse, got %+v", rd.ID, arch, k)
					}
				}
			}
		}
	}
}

// Card brokefarm (RK6186): the broke-route waiver forces HasTP true (the scroll part of the kit) and nothing else: the road max
// life floor stays. A hero with a real scroll and too little life is refused too (underground_passage: life 180 melee; the caster
// floor was dropped by card upfloor, so the caster is refused only by level).
func TestBrokeWaiveKeepsTheRoadLifeFloor(t *testing.T) {
	r := mustRows(t)
	const pit = 10
	for _, c := range []struct {
		arch    string
		maxLife int
	}{{"melee", 91}, {"caster", 78}} {
		v := hero(c.arch)
		v.Level, v.MaxLife, v.Life, v.InTown, v.Area, v.HasTP = 20, c.maxLife, c.maxLife, false, 2, true // waived: a forced scroll
		got := r.MayEnter(v, pit, Level)
		if c.arch == "caster" {
			if got.Refused {
				t.Errorf("caster waived, life %d: %+v, want admitted (no caster life floor)", c.maxLife, got)
			}
		} else if !got.Refused || got.Row != "underground_passage" || got.Need != NeedTooWeak {
			t.Errorf("%s waived, low life: %+v, want the life refusal", c.arch, got)
		}
		v.Level = 1
		if got := r.MayEnter(v, pit, Level); !got.Refused {
			t.Errorf("%s clvl 1 waived: admitted, want a refusal", c.arch)
		}
	}
}

const (
	cathedral = 33
	catacombs = 34
	catacomb4 = 37
	farmField = stonyField
)

// brokeHero is the RK6186 hero: clvl 19, 138 max life, no potion, 20 gold, a forced scroll (the waiver), in the Cold Plains.
func brokeHero(arch string) View {
	v := hero(arch)
	v.Level, v.MaxLife, v.Life, v.Healing, v.Gold, v.InTown, v.Area = 19, 138, 138, 0, 20, false, 3
	v.MercKnown, v.MercAlive = true, false
	v.Fields = []int{bloodMoor, farmField}
	return v
}

// AC1/AC2 (card brokefarm): the broke waived hero is refused every Cathedral and Catacombs row and may farm the field; both families.
func TestBrokeWaivedHeroIsRefusedTheCatacombsAndMayFarm(t *testing.T) {
	r := mustRows(t)
	for _, arch := range []string{"caster", "melee"} {
		v := brokeHero(arch)
		for _, a := range []int{32, cathedral, catacombs, 35, 36, catacomb4} {
			if got := r.MayEnter(v, a, QuestWalk); !got.Refused || got.Row != "act1_cathedral_catacombs" {
				t.Errorf("%s area %d: %+v, want the catacombs row to refuse", arch, a, got)
			}
		}
		if got := r.MayEnter(v, farmField, Farm); got.Refused {
			t.Errorf("%s field farm: %q, want admitted", arch, got.Why)
		}
	}
}

// SoloLeveling has no life or merc check before a boss (owner 2026-12-20, V-doc): the row asks level 11 and one healing potion only, so a dead or unknown merc does not refuse a fit hero.
func TestCatacombsRowAdmitsAFitHero(t *testing.T) {
	r := mustRows(t)
	for _, arch := range []string{"caster", "melee"} {
		fit := hero(arch)
		fit.Level, fit.MaxLife, fit.Life, fit.InTown, fit.Area = 25, 260, 260, false, 3
		fit.MercKnown, fit.MercAlive = true, true
		if got := r.MayEnter(fit, catacombs, QuestWalk); got.Refused {
			t.Errorf("%s fit hero: %q, want admitted", arch, got.Why)
		}
		fit.MercAlive = false
		if got := r.MayEnter(fit, catacombs, QuestWalk); got.Refused {
			t.Errorf("%s dead merc: %q, want admitted (no merc rule on this row)", arch, got.Why)
		}
		fit.MercKnown = false
		if got := r.MayEnter(fit, catacombs, QuestWalk); got.Refused {
			t.Errorf("%s unknown merc: %q, want no merc rule", arch, got.Why)
		}
	}
}

// Card tpbuyfirst: PortalWhy is the one portal rule of the road kit; MayEnter says its words, and a forced scroll (the waiver)
// opens it.
func TestPortalWhyIsTheRoadKitRule(t *testing.T) {
	if why, lacks := PortalWhy("x", 1, false); !lacks || why != "no town portal for the x road" {
		t.Errorf("no scroll: %q %v", why, lacks)
	}
	if _, lacks := PortalWhy("x", 1, true); lacks {
		t.Error("with a scroll or the waiver the portal is not lacking")
	}
	if _, lacks := PortalWhy("x", 0, false); lacks {
		t.Error("a road row without a portal kit lacks nothing")
	}
	r := mustRows(t)
	want, _ := PortalWhy("underground_passage", 1, false)
	for _, arch := range []string{"melee", "caster"} {
		v := hero(arch)
		v.Level, v.MaxLife, v.Life = 20, 400, 400
		v.HasTP = false
		if got := r.MayEnter(v, darkWood, QuestWalk); !got.Refused || got.Why != want {
			t.Errorf("%s no scroll: %+v, want the refusal %q", arch, got, want)
		}
		v.HasTP = true
		if got := r.MayEnter(v, darkWood, QuestWalk); got.Refused {
			t.Errorf("%s forced scroll: %+v, want open", arch, got)
		}
	}
}

// Card upfloor: the caster life floor of underground_passage is gone (the SoloLeveling Sorceress table holds 50 life at clvl 11),
// the level and kit floors stay and the melee floor stays. The unknown-class error and the bot-side verdict are in
// internal/bot/upfloor_test.go.
func TestUndergroundPassageCasterLifeFloorDropped(t *testing.T) {
	r := mustRows(t)
	const pit = 10
	v := hero("caster")
	v.Level, v.MaxLife, v.Life, v.InTown, v.Area = 8, 50, 50, true, 1
	if got := r.MayEnter(v, pit, Level); got.Refused {
		t.Errorf("caster clvl 8 life 50 with kit: %+v, want admitted", got)
	}
	v.Level = 7
	if got := r.MayEnter(v, pit, Level); !got.Refused {
		t.Errorf("caster clvl 7: admitted, the level floor must stay")
	}
	m := hero("melee")
	m.MaxLife, m.Life = 100, 100
	if got := r.MayEnter(m, pit, Level); !got.Refused || got.Need != NeedTooWeak {
		t.Errorf("melee life 100: %+v, want the melee life floor", got)
	}
}
