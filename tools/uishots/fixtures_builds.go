package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/watch"
)

// mountBuilds serves the Points page and its Build tab (/watch/points, ?tab=build) from the real points desk over a fixture
// Paladin: the cards and details come from the shipped build catalogue (internal/plandata), the build files are a few of its
// real plan table names with an experimental one, and auto-allocation is on. No real hero data. Card buildcards.
func mountBuilds(m *http.ServeMux, class string) {
	// the class decides the hero and its plan tables (card uiplanpage: the Plan page is checked for a Sorceress and a Paladin)
	kind := builtClasses[class]
	if kind.name == "" {
		kind = builtClasses["paladin"]
	}
	p := d2.Player{Class: kind.class, Level: 14, Strength: 30, Vitality: 40, StatPoints: 3, SkillPoints: 1, Gold: 1240, StashGold: 20000, Area: 1}
	tb := points.Tables{
		Classes: []*data.CharClass{{Name: kind.name, Code: kind.code, Str: 25, LifePerVit: 12, ManaPerEnergy: 6}},
		Skills:  []*data.Skill{{ID: 96, Key: kind.skills[0], Name: kind.skills[0], Class: kind.code, Page: 1, ReqLevel: 1, MaxLevel: 20, Aura: true}},
	}
	row := func(n int, s string, pts int) points.PreviewRow {
		return points.PreviewRow{Clvl: n, Skills: []points.PreviewSkill{{Skill: s, Points: pts}}, Stats: map[string]int{"vit": 5}}
	}
	dir, _ := os.MkdirTemp("", "uishots-points-")
	newDesk := func(hero string) *points.Desk {
		// a locked build that took over its later table (the allocator handoff line, cards #1155 and #1176): the Build tab and the Points page
		// then carry the long plan sentence and the spent / unspent / waiting text
		for _, h := range []string{"Locked", "Switch", "SwitchGold"} {
			if hero == h {
				os.WriteFile(filepath.Join(dir, h+".points.json"), []byte(kind.locked), 0o600)
			}
		}
		// the class default plan picked by the app for a hero with none (plan=default): the page says so and choosing is free
		if hero == "Default" {
			os.WriteFile(filepath.Join(dir, "Default.points.json"), []byte(strings.Replace(kind.locked, `"locked":true`, `"locked":true,"source":"default"`, 1)), 0o600)
		}
		// the same hero with Auto-spend off (plan=paused): the points wait, the plus buttons and the Waiting on you section show
		if hero == "Paused" {
			os.WriteFile(filepath.Join(dir, "Paused.points.json"), []byte(strings.Replace(kind.locked, `"autopilot":true`, `"autopilot":true,"autoSpend":false`, 1)), 0o600)
		}
		d := points.NewDesk(points.Config{
			Hero: hero, T: tb, Dir: dir,
			Builds: func() []points.BuildInfo {
				k := kind.skills
				pre := []points.PreviewRow{row(2, k[0], 1), row(4, k[1], 1), row(6, k[2], 2), row(12, k[0], 1), row(14, k[1], 1), row(18, k[2], 3), row(30, k[0], 2)}
				var out []points.BuildInfo
				for _, t := range kind.tables {
					out = append(out, points.BuildInfo{Name: t, Label: t, Class: class, Tier: points.BuildSupported, Preview: pre})
				}
				if kind.exp != "" {
					ex := points.BuildInfo{Name: kind.exp, Label: kind.exp, Class: class, Tier: points.BuildExperimental, Preview: pre}
					ex.Needs = []points.Need{{Skill: "Concentration", Tier: "unsupported", Reason: "no rule"}}
					out = append(out, ex)
				}
				return out
			},
			Respec: func() points.RespecParams { return points.RespecParams{BaseGold: 1000, PerLevel: 100, FirstFree: 0} },
			Player: func() *d2.Player { q := p; return &q },
			Fresh:  func(context.Context) (*d2.Player, error) { q := p; return &q, nil },
		})
		// the player's plan switch (card planrespecgo): Switch has the free respec open, SwitchGold has it used and a paid respec ready,
		// Locked has it used and no paid respec (the plan page then says why the button is closed)
		tok := map[string]d2.RespecToken{"Switch": d2.TokenOpen, "SwitchGold": d2.TokenUsed, "Locked": d2.TokenUsed}
		if t, ok := tok[hero]; ok {
			d.SetSwitch(&points.SwitchHooks{Token: func(int) d2.RespecToken { return t }, GoldReady: hero == "SwitchGold"})
		}
		return d
	}
	// the page's query plan=1 (the poll carries it as the Referer) picks the hero whose build is locked on its later plan; every other
	// builds page keeps the unlocked hero (the Choose flow needs it)
	serve := func(hero string) http.Handler {
		api := watch.NewPointsAPI()
		api.Bind(newDesk(hero))
		return api.Handler()
	}
	plain, locked, paused := serve("Fixture"), serve("Locked"), serve("Paused")
	sw, swGold, dflt := serve("Switch"), serve("SwitchGold"), serve("Default")
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Referer(), "plan=switchgold") {
			swGold.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Referer(), "plan=switch") {
			sw.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Referer(), "plan=default") {
			dflt.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Referer(), "plan=paused") {
			paused.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Referer(), "plan=1") {
			locked.ServeHTTP(w, r)
			return
		}
		plain.ServeHTTP(w, r)
	})
	for _, r := range watch.PointsRoutes {
		m.Handle(r, h)
	}
}

// builtClasses are the fixture heroes of the Plan page: the class, its plan tables (named like the shipped ones), the skills of the
// preview rows and the stored state of the locked hero (the plan hands over at level 30 where the catalogue has a later table).
var builtClasses = map[string]struct {
	name, code, locked, exp string
	class                   d2.Class
	skills, tables          []string
}{
	"paladin": {name: "Paladin", code: "pal", class: d2.Paladin, skills: []string{"Might", "Holy Fire", "Blessed Hammer"}, exp: "paladin_hammerdin_endgame90",
		tables: []string{"paladin-normal30", "paladin-normal30-v2", "paladin_hammerdin_guide", "paladin-zealot-lite"},
		locked: `{"autopilot":true,"build":"paladin-normal30","locked":true,"lockedAtLevel":12,"plan":"paladin-normal30-v2","planAtLevel":30}`},
	"sorceress": {name: "Sorceress", code: "sor", class: d2.Sorceress, skills: []string{"Frozen Armor", "Ice Bolt", "Glacial Spike"}, exp: "sorceress_blizzard_endgame90",
		tables: []string{"sorceress_normal30", "primary-blizzard", "sorceress_fire_normal30", "fallback-lightning"},
		locked: `{"autopilot":true,"build":"sorceress_normal30","locked":true,"lockedAtLevel":12}`},
}
