package journal

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func fightModel(t *testing.T, file, hero string) *FightModel {
	t.Helper()
	b, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	fm := NewFightModel()
	fm.Hero = hero
	for _, ln := range bytes.Split(b, []byte("\n")) {
		if l, ok := Parse(ln); ok {
			fm.Feed(l)
		}
	}
	fm.Finish()
	return fm
}

func TestFightMetrics(t *testing.T) {
	fm := fightModel(t, "fights.jsonl", "")
	if fm.Degraded || len(fm.Fights) != 2 {
		t.Fatalf("degraded %v fights %d", fm.Degraded, len(fm.Fights))
	}
	p, s := fm.Fights[0], fm.Fights[1]
	if p.Hero != "Paladin" || p.Kills != 2 || p.Attacks != 7 || p.IdleMs != 3500 {
		t.Errorf("paladin %+v", p)
	}
	if p.Thrash != 1 || p.Switches != 2 {
		t.Errorf("thrash %d switches %d, want the A-B-A switch counted once", p.Thrash, p.Switches)
	}
	if p.FirstAtkMs != 900 {
		t.Errorf("first attack %d", p.FirstAtkMs)
	}
	if c := p.Causes["preempted_by:kite"]; c == nil || c.IdleMs != 3200 || c.Lines != 1 {
		t.Errorf("kite cause %+v", c)
	}
	if p.NeverAtk != 1 { // monster 13 stood at dist 2 and was only ever named by a no_los line
		t.Errorf("adjacent never attacked %d", p.NeverAtk)
	}
	if s.Hero != "Sorceress" || s.Thrash != 0 || s.IdleMs != 0 || s.NeverAtk != 0 {
		t.Errorf("sorceress %+v", s)
	}
	if len(fm.Outside) != 1 || fm.Outside[0].Family != "chores" {
		t.Errorf("outside %+v", fm.Outside)
	}
	if len(fm.Worst) != 1 || fm.Worst[0].Ms != 3200 || fm.Worst[0].T != 2400 {
		t.Errorf("worst %+v", fm.Worst)
	}
	var sum = map[string]HeroSummary{}
	for _, h := range fm.Summary {
		sum[h.Hero] = h
	}
	if sum["Paladin"].IdlePct < 30 || sum["Sorceress"].IdlePct != 0 {
		t.Errorf("summary %+v", sum)
	}
}

func TestFightsDegraded(t *testing.T) {
	fm := fightModel(t, "fights_degraded.jsonl", "Paladin")
	if !fm.Degraded || len(fm.Fights) != 3 {
		t.Fatalf("degraded %v fights %d", fm.Degraded, len(fm.Fights))
	}
	var out bytes.Buffer
	fm.RenderFights(&out, 10)
	if !strings.HasPrefix(out.String(), "DEGRADED:") || !strings.Contains(out.String(), "approach: no shot") {
		t.Errorf("render:\n%s", out.String())
	}
	if f := fm.Fights[2]; f.FirstAtkMs != 12000 || f.Moves != 30 {
		t.Errorf("fight %+v", f)
	}
}

func TestFightGolden(t *testing.T) {
	fm := fightModel(t, "fights.jsonl", "")
	var out bytes.Buffer
	fm.RenderFights(&out, 10)
	want, err := os.ReadFile("testdata/fights.report.golden")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		_ = os.WriteFile("testdata/fights.report.golden", out.Bytes(), 0o644)
		return
	}
	if err != nil || out.String() != string(want) {
		t.Errorf("report differs from testdata/fights.report.golden (UPDATE_GOLDEN=1 rewrites):\n%s", out.String())
	}
}

func TestFightHTMLSelfContained(t *testing.T) {
	fm := fightModel(t, "fights.jsonl", "")
	var out bytes.Buffer
	if err := fm.HTML(&out, HTMLOpts{Title: "x </script>", RefreshSec: 5, Clip: "a.mp4", ClipOffset: 12}); err != nil {
		t.Fatal(err)
	}
	h := out.String()
	for _, bad := range []string{"http://", "https://", "src=", "<link", "@import", "x </script>"} {
		if strings.Contains(strings.ReplaceAll(strings.ReplaceAll(h, "http://www.w3.org/2000/svg", ""), "http://www.w3.org/1999/xhtml", ""), bad) {
			t.Errorf("page contains %q", bad)
		}
	}
	i := strings.Index(h, `<script id="data" type="application/json">`)
	if i < 0 {
		t.Fatal("no data block")
	}
	blk := h[i+len(`<script id="data" type="application/json">`):]
	blk = blk[:strings.Index(blk, "</script>")]
	var v struct {
		Fights []json.RawMessage `json:"fights"`
		Clip   string            `json:"clip"`
	}
	if err := json.Unmarshal([]byte(blk), &v); err != nil || len(v.Fights) != 2 || v.Clip != "a.mp4" {
		t.Errorf("data block: %v %d %q", err, len(v.Fights), v.Clip)
	}
	if !strings.Contains(h, `http-equiv="refresh"`) || !strings.Contains(h, "prefers-color-scheme") {
		t.Error("refresh or dark mode missing")
	}
}
