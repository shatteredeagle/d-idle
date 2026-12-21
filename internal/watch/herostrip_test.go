package watch

import (
	"d2lod-bot/internal/plandata"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// whoLine of the band's hero strip (node, skipped without it): a part the bot has not reported is left out, never shown as zero.
func TestHeroStripLineJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	js, err := webFS.ReadFile("web/panels/hero-meters/panel.js")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "p.mjs"), js, 0o600)
	harness := `
import { whoLine } from './p.mjs';
const out = {
  full: whoLine({ name: 'Zapp', class: 'Paladin', level: 12, difficulty: 'Normal', area: 'Cold Plains', gold: 12345 }, 2),
  sorc: whoLine({ name: 'Simmy', class: 'Sorceress', level: 6, area: 'Rogue Encampment', gold: null }, 0),
  one: whoLine({ name: 'Zapp', class: 'Amazon', level: 3 }, 1),
  none: whoLine({ name: 'Zapp' }, null),
};
console.log(JSON.stringify(out));`
	f := filepath.Join(dir, "h.mjs")
	os.WriteFile(f, []byte(harness), 0o600)
	b, err := exec.Command(node, f).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	for _, want := range []string{
		`"full":"Zapp · Paladin, level 12 · Normal · Cold Plains · 12,345 gold · 2 deaths"`,
		`"sorc":"Simmy · Sorceress, level 6 · Rogue Encampment · 0 deaths"`,
		`"one":"Zapp · Amazon, level 3 · 1 death"`,
		`"none":"Zapp"`,
	} {
		if !strings.Contains(string(b), strings.ReplaceAll(want, `·`, "·")) {
			t.Errorf("missing %s in\n%s", want, b)
		}
	}
}

// The quest board's Andariel line (panels/quest-board bossLine) reads the level out of the act gate's own reason text and keys the other
// needs on the gate codes (the torso need is gone from these rows since card sleconkit); this pins the producer to that reading, for a summoner and a melee row that still carry a level gate.
// Every class now has its own 'none' row without a level gate (owner decisions 2026-12-18 and 2026-12-21, card slgate-none), so the
// archetype rows, which still carry the level gate, are read here with no class row ("" falls through to the archetype).
func TestActGateReasonsMatchTheBossLine(t *testing.T) {
	for _, c := range []struct{ arch, class string }{{"summoner", ""}, {"melee", ""}} {
		g, err := plandata.ActGateFor(plandata.GateAndariel, "normal", c.arch, c.class)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, s := range g.Short(plandata.ActHero{Level: 1, Potions: 0, ResistKnown: false}) {
			got[s.Code] = s.Text
		}
		if !regexp.MustCompile(`level \d+`).MatchString(got["gate_level"]) || got["gate_potions"] == "" {
			t.Errorf("%s: gate reasons %v no longer fit the page's reading", c.arch, got)
		}
	}
}
