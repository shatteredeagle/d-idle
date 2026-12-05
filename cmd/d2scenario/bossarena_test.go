package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

var andy = arenaBosses["andariel"]

func baseParams(class string) arenaParams {
	p := arenaParams{Level: 20, Gear: "T10", Merc: true, Belt: "hp1,hp1,hp1,hp1"}
	if class == "Sorceress" {
		p.Belt = "hp1,hp1,mp1,mp1"
	}
	return p
}

func TestArenaBuildTwoClasses(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		plan, scs, err := arenaBuild(andy, class, 11, 3, "level", []string{"16", "18", "22"}, baseParams(class), nil)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		if len(plan.Cells) != 3 || len(scs) != 3 {
			t.Fatalf("%s: %d cells", class, len(plan.Cells))
		}
		s := scs[1]
		if s.Pre.Start != "field" || s.Pre.Area != 37 || s.Pre.Level != 18 || s.Pre.GearTier != class+"/T10" || s.Pre.Merc == nil {
			t.Errorf("%s: pre %+v", class, s.Pre)
		}
		if s.Trigger.Driver != scenario.DriverBoardTaps || len(s.Trigger.TapChunks) != 1 || s.Trigger.TapChunks[0] != "andariel" || !strings.Contains(s.Provenance, "CHEATED/IMPOSSIBLE-setup") {
			t.Errorf("%s: trigger %q provenance %q", class, s.Trigger.Goals, s.Provenance)
		}
		if got := strings.Join(s.Pre.Belt, ","); got != baseParams(class).Belt {
			t.Errorf("%s: belt %s", class, got)
		}
		if plan.Cells[0].ID != fmt.Sprintf("boss.arena.andariel.%s.level.16", strings.ToLower(class)) {
			t.Errorf("id %s", plan.Cells[0].ID)
		}
	}
}

func TestArenaBuildRefusals(t *testing.T) {
	p := baseParams("Paladin")
	cases := []struct {
		name, axis string
		vals       []string
		p          arenaParams
		want       string
	}{
		{"tier above level", "level", []string{"15"}, arenaParams{Level: 15, Gear: "T18", Belt: p.Belt}, "clvl 18"},
		{"two axes cannot be given", "level,gear", []string{"15"}, p, "one parameter per sweep"},
		{"no values", "level", nil, p, "empty"},
		{"unknown tier", "gear", []string{"T99"}, p, "no tier"},
		{"retreat without the adapter knob", "retreat", []string{"on"}, p, arenaRetreatKnob},
		{"bad merc word", "merc", []string{"maybe"}, p, "on or off"},
	}
	for _, c := range cases {
		_, _, err := arenaBuild(andy, "Paladin", 11, 3, c.axis, c.vals, c.p, nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err %v, want %q", c.name, err, c.want)
		}
	}
}

func TestArenaRetreatKnobWhenPresent(t *testing.T) {
	knobs := []byte("| " + arenaRetreatKnob + " | 0 |")
	_, scs, err := arenaBuild(andy, "Sorceress", 3, 2, "retreat", []string{"off", "on"}, baseParams("Sorceress"), knobs)
	if err != nil {
		t.Fatal(err)
	}
	if scs[0].Trigger.Knobs[arenaRetreatKnob] != 0 || scs[1].Trigger.Knobs[arenaRetreatKnob] != 1 {
		t.Errorf("knobs %v %v", scs[0].Trigger.Knobs, scs[1].Trigger.Knobs)
	}
	_, scs, _ = arenaBuild(andy, "Sorceress", 3, 2, "chicken", []string{"10", "25"}, baseParams("Sorceress"), nil)
	if scs[0].Trigger.Knobs["combat.chickenPct"] != 10 {
		t.Errorf("chicken knob %v", scs[0].Trigger.Knobs)
	}
	if _, has := scs[0].Trigger.Knobs[arenaRetreatKnob]; has {
		t.Error("retreat knob written although the adapter knob does not exist")
	}
}

const logKill = `{"msg":"minute","area":1,"potionsUsed":3,"hitsTaken":9,"hpMinPct":10}
{"msg":"minute","area":37,"potionsUsed":3,"hitsTaken":4,"hpMinPct":80}
{"msg":"minute","area":37,"potionsUsed":7,"hitsTaken":11,"hpMinPct":38}
{"msg":"combat kill","monster":"Andariel"}
{"msg":"boss run","boss":"Andariel","killed":true,"phases":"outer-clear,stage,stage-retreat,approach,stage-retreat","elapsed":"2m30s"}
not json
`

const logDeath = `{"msg":"minute","area":37,"potionsUsed":0,"hitsTaken":6,"hpMinPct":55}
{"msg":"merc: died"}
{"msg":"character died","area":37}
{"msg":"boss run","boss":"Andariel","killed":false,"phases":"approach","elapsed":"30s","err":"bot: portal opened: boss: escaped to town"}
{"msg":"boss run","boss":"Andariel","killed":false,"phases":"approach,chicken","elapsed":"1m0s","err":"boss: left the game"}
`

func TestParseAttempt(t *testing.T) {
	a, err := ParseAttempt(strings.NewReader(logKill), 37, "Andariel", true)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Killed || a.Died || a.TTKSec != 150 || a.LowestLife != 38 || a.Potions != 4 || a.Trips != 2 || a.Hits != 15 || a.MercAlive == nil || !*a.MercAlive {
		t.Errorf("kill attempt %+v", a)
	}
	d, _ := ParseAttempt(strings.NewReader(logDeath), 37, "Andariel", true)
	if d.Killed || !d.Died || d.TTKSec != -1 || d.LowestLife != 0 || d.MercAlive == nil || *d.MercAlive {
		t.Errorf("death attempt %+v", d)
	}
	if d.End != EndDied || strings.Join(d.Tries, ",") != "safety-portal,leave-game" || a.End != EndKilled {
		t.Errorf("ends %q %v %q", d.End, d.Tries, a.End)
	}
	n, _ := ParseAttempt(strings.NewReader(logDeath), 37, "Andariel", false)
	if n.MercAlive != nil {
		t.Error("merc_alive set for a run without merc")
	}
}

func TestReadArenaAndText(t *testing.T) {
	dir := t.TempDir()
	plan, _, err := arenaBuild(andy, "Paladin", 11, 2, "level", []string{"16", "18"}, baseParams("Paladin"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeJSONFile(filepath.Join(dir, "cells.json"), plan); err != nil {
		t.Fatal(err)
	}
	put := func(cell, rep, body string) {
		d := filepath.Join(dir, cell, rep)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "x_Paladin_11.bot.log"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(plan.Cells[0].ID, "rep1", logKill)
	put(plan.Cells[0].ID, "rep2", logDeath)
	put(plan.Cells[1].ID, "rep1", logKill)
	put(plan.Cells[1].ID, "rep2", logKill)
	rep, err := ReadArena(dir)
	if err != nil {
		t.Fatal(err)
	}
	c0, c1 := rep.Cells[0], rep.Cells[1]
	if c0.N != 2 || c0.Kills != 1 || c0.Deaths != 1 || c0.KillRate != 0.5 || c0.MinLife != 0 || c0.MedTTK != 150 || c0.MercLive != 1 {
		t.Errorf("cell 0 %+v", c0)
	}
	if c1.KillRate != 1 || c1.Potions != 4 || c1.Trips != 2 {
		t.Errorf("cell 1 %+v", c1)
	}
	if c0.Tries != 3 || c0.Cancels != 1 || c0.Ends[EndDied] != 1 || c0.Ends[EndKilled] != 1 {
		t.Errorf("tries %d cancels %d ends %v", c0.Tries, c0.Cancels, c0.Ends)
	}
	var b bytes.Buffer
	rep.Text(&b)
	for _, w := range []string{"CHEATED/IMPOSSIBLE-setup", "MECHANICS ONLY", "50%", "100%", "safety cancel", "died:1"} {
		if !strings.Contains(b.String(), w) {
			t.Errorf("table lacks %q:\n%s", w, b.String())
		}
	}
}

// The bot plays on after the boss died: a later death or low minute is not part of the attempt.
func TestParseAttemptStopsAtTheKill(t *testing.T) {
	log := logKill + `{"msg":"character died","area":37}
{"msg":"minute","area":37,"potionsUsed":9,"hitsTaken":50,"hpMinPct":0}
`
	a, _ := ParseAttempt(strings.NewReader(log), 37, "Andariel", true)
	if !a.Killed || a.Died || a.LowestLife != 38 || a.Potions != 4 {
		t.Errorf("attempt %+v", a)
	}
}

// -build puts an opt-in leveler table into trigger.build; a table of another class is refused by the scenario check.
func TestArenaBuildFlag(t *testing.T) {
	p := baseParams("Sorceress")
	p.Build = "sorceress_normal30_atk"
	plan, scs, err := arenaBuild(andy, "Sorceress", 11, 1, "level", []string{"18"}, p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scs[0].Trigger.Build != "sorceress_normal30_atk" || plan.Cells[0].Params.Build != p.Build {
		t.Errorf("build not carried: %q %+v", scs[0].Trigger.Build, plan.Cells[0].Params)
	}
	q := baseParams("Paladin")
	if _, scs, err = arenaBuild(andy, "Paladin", 11, 1, "level", []string{"18"}, q, nil); err != nil || scs[0].Trigger.Build != "" {
		t.Errorf("no build must stay empty: %v %q", err, scs[0].Trigger.Build)
	}
	q.Build = "sorceress_normal30_atk"
	if _, _, err = arenaBuild(andy, "Paladin", 11, 1, "level", []string{"18"}, q, nil); err == nil {
		t.Error("a Sorceress table for a Paladin cell was accepted")
	}
}

// -from-town starts in town (the board's Start tap runs the boss run) and -behaviour sets the knob of the arms; both classes.
func TestArenaFromTownAndBehaviourArm(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		for _, arm := range []string{"on", "off", ""} {
			p := baseParams(class)
			p.FromTown, p.Behaviour = true, arm
			_, scs, err := arenaBuild(andy, class, 600, 1, "level", []string{"14"}, p, nil)
			if err != nil {
				t.Fatalf("%s: %v", class, err)
			}
			s := scs[0]
			if s.Pre.Start != "town" || s.Pre.Area != 0 || s.Pre.ClearSpare != "" {
				t.Errorf("%s: pre start %q area %d spare %q", class, s.Pre.Start, s.Pre.Area, s.Pre.ClearSpare)
			}
			v, has := s.Trigger.Knobs["boss.behaviour"]
			want := map[string]any{"on": 1, "off": 0}[arm]
			if arm == "" && has || arm != "" && v != want {
				t.Errorf("%s arm %q: knob %v (set %v)", class, arm, v, has)
			}
		}
	}
}

// A Necromancer cell builds at every tier with either candidate table (Teeth and Bone Spear leveling table, summoner default);
// a table of another class is refused; the Paladin and Sorceress rows keep building (card necrotiers).
func TestArenaNecromancerBothBuilds(t *testing.T) {
	for _, build := range []string{"", "necromancer_leveling_normal30", "necromancer_summoner_normal30"} {
		p := arenaParams{Level: 30, Gear: "T10", Merc: true, Belt: "hp1,hp1,mp1,mp1", Build: build}
		plan, scs, err := arenaBuild(andy, "Necromancer", 11, 3, "gear", []string{"T10", "T18", "T30"}, p, nil)
		if err != nil {
			t.Fatalf("build %q: %v", build, err)
		}
		if len(plan.Cells) != 3 || scs[1].Pre.GearTier != "Necromancer/T18" || scs[0].Trigger.Build != build {
			t.Errorf("build %q: %+v %q", build, scs[1].Pre.GearTier, scs[0].Trigger.Build)
		}
	}
	p := arenaParams{Level: 30, Gear: "T10", Belt: "hp1,hp1,mp1,mp1", Build: "sorceress_normal30_atk"}
	if _, _, err := arenaBuild(andy, "Necromancer", 11, 1, "level", []string{"18"}, p, nil); err == nil {
		t.Error("a Sorceress table for a Necromancer cell was accepted")
	}
	p.Build, p.Level = "necromancer_leveling_normal30", 12
	p.Gear = "T18"
	if _, _, err := arenaBuild(andy, "Necromancer", 11, 1, "level", []string{"12"}, p, nil); err == nil || !strings.Contains(err.Error(), "clvl 18") {
		t.Errorf("tier above level: %v", err)
	}
}
