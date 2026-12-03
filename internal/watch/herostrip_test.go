package watch

import (
	"os"
	"os/exec"
	"path/filepath"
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
