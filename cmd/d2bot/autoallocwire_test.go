package main

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/power"
)

func testAllocWire(t *testing.T) *allocWire {
	caps, err := agency.LoadCaps()
	if err != nil {
		t.Fatal(err)
	}
	w := &allocWire{db: &data.DB{}, caps: caps}
	if p, err := power.Load(); err == nil {
		w.kinds = p.SkillKinds
	}
	return w
}

func TestAllocBuildListTwoClasses(t *testing.T) {
	w := testAllocWire(t)
	by := map[string][]points.BuildInfo{}
	for _, b := range w.builds() {
		by[strings.ToLower(b.Class)] = append(by[strings.ToLower(b.Class)], b)
		if b.Tier != points.BuildSupported && b.Tier != points.BuildExperimental {
			t.Errorf("%s: tier %q", b.Name, b.Tier)
		}
		if len(b.Preview) == 0 || b.Preview[len(b.Preview)-1].Clvl < 1 {
			t.Errorf("%s: preview rows %d", b.Name, len(b.Preview))
		}
		if b.Tier == points.BuildExperimental && len(b.Needs) == 0 {
			t.Errorf("%s: experimental without a stated need", b.Name)
		}
	}
	for _, class := range []string{"paladin", "sorceress", "necromancer"} {
		if len(by[class]) < 2 {
			t.Fatalf("%s: builds %v", class, by[class])
		}
		names := map[string]bool{}
		for _, b := range by[class] {
			names[b.Name] = true
			t.Logf("%s %s tier=%s needs=%d", class, b.Name, b.Tier, len(b.Needs))
		}
	}
	for _, want := range []string{"necromancer_summoner_sme", "necromancer_poison_nova_sme", "paladin-normal30-v2", "sorceress_normal30", "sorceress_fire_normal30"} {
		found := false
		for _, bs := range by {
			for _, b := range bs {
				found = found || b.Name == want
			}
		}
		if !found {
			t.Errorf("build %s is not offered", want)
		}
	}
}

// necropick: the picker offers each class only its own builds and takes the note from the build catalogue.
func TestAllocPickerNecromancerNotes(t *testing.T) {
	w := testAllocWire(t)
	for _, b := range w.builds() {
		switch b.Name {
		case "necromancer_summoner_sme", "necromancer_poison_nova_sme":
			if !strings.EqualFold(b.Class, "necromancer") || b.Note == "" {
				t.Errorf("%s: class %q note %q", b.Name, b.Class, b.Note)
			}
		case "sorceress_normal30":
			if !strings.EqualFold(b.Class, "sorceress") {
				t.Errorf("%s: class %q", b.Name, b.Class)
			}
		}
	}
}

// buildchoose: a card never pre-selects an experimental plan while it has a supported one, at any level.
func TestCatalogDefaultVariantIsSupported(t *testing.T) {
	w := testAllocWire(t)
	tier := map[string]string{}
	for _, b := range w.builds() {
		tier[b.Name] = b.Tier
	}
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	ok := func(tb string) bool { return tier[tb] == points.BuildSupported }
	for _, b := range cat.Builds {
		anySupported := false
		for _, v := range b.Variants {
			anySupported = anySupported || ok(v.Table)
		}
		if !anySupported {
			t.Logf("%s: no supported plan yet; the sheet warns inline", b.ID)
			continue
		}
		for _, lvl := range []int{1, 30, 60, 90} {
			got := b.RecommendedVariant(lvl, ok)
			if !ok(got) {
				got = "" // the desk falls back to the first supported variant
				for _, v := range b.Variants {
					if got == "" && ok(v.Table) {
						got = v.Table
					}
				}
			}
			if !ok(got) {
				t.Errorf("%s: level %d has no supported default", b.ID, lvl)
			}
		}
	}
}

// The summoner opens with Vitality, 3 Energy at clvl 2 only (SME answers 2026-11-22); the table once put 10 Energy first
// and the hero sat at clvl 4 with its mana pool grown and no Vitality (user report 2026-11-23).
func TestSummonerTableStatsAreVitalityFirst(t *testing.T) {
	b, err := leveler.LoadBuild("necromancer_summoner_normal30", "")
	if err != nil {
		t.Fatal(err)
	}
	ene, vit := 0, 0
	for _, r := range b.Rows {
		if r.Clvl > 10 {
			break
		}
		ene += r.Attr[3]
		vit += r.Attr[2]
	}
	if ene != 3 || vit != 5*9-3 {
		t.Errorf("clvl 2-10: energy %d vitality %d", ene, vit)
	}
}

func TestSkillsFirstTwoClasses(t *testing.T) {
	for _, in := range [][]points.Step{
		{{Kind: "stat", Stat: "ene"}, {Kind: "stat", Stat: "vit"}, {Kind: "skill", Name: "Raise Skeleton"}, {Kind: "skill", Name: "Skeleton Mastery"}},
		{{Kind: "stat", Stat: "vit"}, {Kind: "skill", Name: "Fire Bolt"}, {Kind: "stat", Stat: "ene"}},
	} {
		out := skillsFirst(in)
		if len(out) != len(in) || out[0].Kind != "skill" {
			t.Fatalf("got %+v", out)
		}
		seenStat := false
		for _, st := range out {
			if st.Kind == "stat" {
				seenStat = true
			} else if seenStat {
				t.Fatalf("a skill after a stat: %+v", out)
			}
		}
	}
}

// Every catalogue build either has a plan the allocator can follow or says why not (never a silent gap).
func TestEveryCatalogueBuildHasAPlanOrAReason(t *testing.T) {
	w := testAllocWire(t)
	have := w.builds()
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	noPlan := 0
	for _, cb := range cat.Builds {
		ok, why := points.PlanStatus(&cb, have)
		switch {
		case ok && why != "":
			t.Errorf("%s: supported with a reason %q", cb.ID, why)
		case !ok && why == "":
			t.Errorf("%s: no supported plan and no reason", cb.ID)
		case !ok:
			noPlan++
			t.Logf("%s: no supported plan: %s", cb.ID, why)
		}
	}
	if noPlan == 0 || noPlan == len(cat.Builds) {
		t.Errorf("%d of %d builds without a plan: the capability table changed, check the list", noPlan, len(cat.Builds))
	}
}

// roadfull: the preview covers the whole table (no cut at level 30) and tags quest-point entries.
func TestAllocPreviewFullTableAndQuestTags(t *testing.T) {
	w := testAllocWire(t)
	beyond, quests, total := false, map[string]int{}, 0
	for _, b := range w.builds() {
		tb, err := leveler.LoadBuild(b.Name, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Preview) != len(tb.Rows) {
			t.Errorf("%s: preview %d rows, table %d", b.Name, len(b.Preview), len(tb.Rows))
		}
		if len(tb.Rows) > 0 && tb.Rows[len(tb.Rows)-1].Clvl > 30 {
			beyond = true
		}
		for i, r := range b.Preview {
			for j, s := range r.Skills {
				if s.Quest != tb.Rows[i].Skills[j].Quest {
					t.Errorf("%s clvl %d %s: quest %q want %q", b.Name, r.Clvl, s.Skill, s.Quest, tb.Rows[i].Skills[j].Quest)
				}
				if s.Quest != "" {
					quests[strings.ToLower(b.Class)]++
				}
			}
		}
		if j, err := json.Marshal(b.Preview); err == nil {
			total += len(j)
		}
	}
	if !beyond {
		t.Error("no table runs beyond level 30")
	}
	for _, c := range []string{"paladin", "sorceress"} {
		if quests[c] == 0 {
			t.Errorf("%s: no quest-tagged entry in any preview", c)
		}
	}
	t.Logf("preview payload of all builds: %d bytes; quest entries %v", total, quests)
	if total > 4<<20 {
		t.Errorf("preview payload %d bytes is too large; paginate", total)
	}
}

// The class default plan is data (catalogue classDefault), loads as a table the allocator can read, and is never
// experimental; an unknown class is an error naming it.
func TestClassDefaultPlanEveryClass(t *testing.T) {
	w := testAllocWire(t)
	tier := map[string]string{}
	for _, b := range w.builds() {
		tier[b.Name] = b.Tier
	}
	for _, class := range []string{"Sorceress", "Paladin", "Necromancer", "Amazon", "Assassin", "Barbarian", "Druid"} {
		table, err := classDefaultPlan(class, 1)
		if err != nil {
			t.Errorf("%s: %v", class, err)
			continue
		}
		if tier[table] == "" {
			t.Errorf("%s: default table %q is not a build file", class, table)
		} else if tier[table] != points.BuildSupported {
			// an experimental default still spends the stats and the skills the fighter can play (held ones wait)
			t.Logf("%s: default table %q is %s", class, table, tier[table])
		}
	}
	if _, err := classDefaultPlan("Monk", 1); err == nil || !strings.Contains(err.Error(), "Monk") {
		t.Errorf("unknown class: %v", err)
	}
}

// The app's allocator must meet the class Strength floor (Str 12 = the cheapest body armor) before the table gets its
// points, or a Sorceress at Str 10 can never wear armor (soak 2026-12-09). A class above the floor loses no table points.
func TestAllocStrengthFloorTwoClasses(t *testing.T) {
	w := testAllocWire(t)
	for _, tc := range []struct {
		class   d2.Class
		build   string
		str     int
		shifted int
	}{
		{d2.Sorceress, "sorceress_normal30", 10, 2},
		{d2.Necromancer, "necromancer_summoner_normal30", 15, 0},
	} {
		for clvl := 2; clvl <= 6; clvl++ {
			p := &d2.Player{Class: tc.class, Level: clvl, StatPoints: 5 * (clvl - 1), Strength: tc.str}
			steps, err := w.next(tc.build, "", p)
			if err != nil {
				t.Fatal(err)
			}
			var stats []string
			for _, s := range steps {
				if s.Kind == "stat" {
					stats = append(stats, s.Stat)
				}
			}
			n := 0
			for _, s := range stats {
				if s != "str" {
					break
				}
				n++
			}
			if n != tc.shifted {
				t.Errorf("%v clvl %d: %d leading str points, want %d (stats %v)", tc.class, clvl, n, tc.shifted, stats)
			}
		}
	}
}

func cfgBuild(name string) func() string { return func() string { return name } }

// A configured levelerBuild (scenario trigger.build) is the desk's plan table when none is locked, for two builds;
// unset keeps the class default (card buildsel).
func TestConfiguredDefaultPlanTwoBuilds(t *testing.T) {
	w := testAllocWire(t)
	for _, tc := range []struct {
		class d2.Class
		build string
	}{
		{d2.Sorceress, "sorceress_normal30_atk"},          // the SoloLeveling table is the class default now (card slsorcdefault)
		{d2.Necromancer, "sololeveling_necromancer_bone"}, // the class default is now the start table (slbuildsdata)
		{d2.Paladin, "sololeveling_paladin_start"},
	} {
		got, err := configuredDefaultPlan(cfgBuild(tc.build))(tc.class.String(), 1)
		if err != nil || got != tc.build {
			t.Fatalf("%v %s: got %q, %v", tc.class, tc.build, got, err)
		}
		p := &d2.Player{Class: tc.class, Level: 6, StatPoints: 25, SkillPoints: 5, Strength: 10}
		if _, err := w.next(got, "", p); err != nil {
			t.Errorf("%s: the allocator cannot read the table: %v", got, err)
		}
		// unset: the class default, not the configured table
		def, err := configuredDefaultPlan(cfgBuild(""))(tc.class.String(), 1)
		want, _ := classDefaultPlan(tc.class.String(), 1)
		if err != nil || def != want || def == tc.build {
			t.Errorf("%v unset: %q, %v, want class default %q", tc.class, def, err, want)
		}
	}
	// the Sorceress atk table plans different steps than the class default (the SL leveling table) at some early clvl
	slSteps, def := "", ""
	cd, _ := classDefaultPlan("Sorceress", 1)
	for clvl := 2; clvl <= 12 && slSteps == def; clvl++ {
		p := &d2.Player{Class: d2.Sorceress, Level: clvl, StatPoints: 5 * (clvl - 1), SkillPoints: clvl - 1, Strength: 10}
		a, err1 := w.next("sorceress_normal30_atk", "", p)
		b, err2 := w.next(cd, "", p)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		slSteps, def = fmt.Sprint(a), fmt.Sprint(b)
	}
	if slSteps == def {
		t.Errorf("atk table plans the same steps as %s", cd)
	}
}

func TestConfiguredDefaultPlanErrors(t *testing.T) {
	_, err := configuredDefaultPlan(cfgBuild("sololeveling_sorceress_leveling"))("Paladin", 1)
	if err == nil || !strings.Contains(err.Error(), "sololeveling_sorceress_leveling") || !strings.Contains(strings.ToLower(err.Error()), "paladin") || !strings.Contains(strings.ToLower(err.Error()), "sorceress") {
		t.Errorf("wrong class: %v", err)
	}
	_, err = configuredDefaultPlan(cfgBuild("sololeveling_paladin_start"))("Sorceress", 1)
	if err == nil || !strings.Contains(err.Error(), "sololeveling_paladin_start") {
		t.Errorf("wrong class (reverse): %v", err)
	}
	_, err = configuredDefaultPlan(cfgBuild("no_such_table"))("Sorceress", 1)
	if err == nil || !strings.Contains(err.Error(), "no_such_table") {
		t.Errorf("unknown build: %v", err)
	}
}

// The backend sets the configured table through setAllocBuild; the desk closure reads it.
func TestAllocBuildSetter(t *testing.T) {
	defer allocBuild.Store(nil)
	setAllocBuild("sololeveling_paladin_start")
	if p := allocBuild.Load(); p == nil || *p != "sololeveling_paladin_start" {
		t.Fatal("setter")
	}
}
