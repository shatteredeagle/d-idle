package watch

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/points"
)

// web/buildcards.js in a stub DOM (node, skipped without it, card uiplanpage): the road, the attribute row, the plan list, the one
// Auto-spend switch and the plan confirm sheet, over the desk's real road JSON and the real /api/plans reply. The sheet has a text golden
// (testdata/choosesheet_dom.txt); UPDATE=1 rewrites it.
func TestBuildCardsDOM(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	rows := []points.PreviewRow{}
	for _, r := range []struct {
		l int
		s string
		n int
	}{{2, "Might", 1}, {3, "Holy Fire", 1}, {6, "Blessed Hammer", 2}, {9, "Holy Fire", 1}, {12, "Might", 1}, {13, "Holy Fire", 1}, {14, "Blessed Hammer", 1}, {15, "Blessed Hammer", 1}, {16, "Might", 1}, {18, "Blessed Hammer", 2}, {20, "Might", 1}, {24, "Blessed Hammer", 2}, {30, "Might", 1}} {
		rows = append(rows, points.PreviewRow{Clvl: r.l, Skills: []points.PreviewSkill{{Skill: r.s, Points: r.n}}, Stats: map[string]int{"vit": 5}})
	}
	mkDesk := func(level int, sk, st int) *points.Desk {
		return points.NewDesk(points.Config{
			Hero: "Testy", Dir: t.TempDir(),
			Builds: func() []points.BuildInfo {
				bs := []points.BuildInfo{
					{Name: "paladin-normal30", Label: "paladin normal30", Class: "paladin", Tier: points.BuildSupported, Preview: rows},
					{Name: "paladin-normal30-v2", Label: "paladin normal30 v2", Class: "paladin", Tier: points.BuildSupported, Preview: rows},
					{Name: "paladin_hammerdin_endgame90", Label: "paladin hammerdin endgame90", Class: "paladin", Tier: points.BuildExperimental, Needs: []points.Need{{Skill: "Concentration", Tier: "unsupported", Reason: "no rule"}, {Skill: "Vigor", Tier: "unproven"}}},
				}
				return bs
			},
			Player: func() *d2.Player {
				return &d2.Player{Class: d2.Paladin, Level: level, SkillPoints: sk, StatPoints: st, Gold: 1240}
			},
		})
	}
	cards, err := mkDesk(14, 1, 0).Cards("Paladin")
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards: %v", err)
	}
	det, err := mkDesk(14, 1, 0).BuildDetail(cards[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	roadOf := func(d *points.Desk) *points.Road {
		r := d.BuildView().Road
		if r == nil {
			t.Fatal("no road")
		}
		return r
	}
	unlocked := roadOf(mkDesk(14, 1, 0))
	d := mkDesk(14, 1, 0)
	if r := d.SetBuild("paladin-normal30", false); !r.OK {
		t.Fatalf("lock: %+v", r)
	}
	locked := roadOf(d)
	if r := d.SetAutoSpend(false, locked.AutoSpend.Rev); !r.OK {
		t.Fatalf("pause: %+v", r)
	}
	paused := roadOf(d)
	cat, err := plandata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	bs, err := cat.ForClass("paladin")
	if err != nil {
		t.Fatal(err)
	}
	pv, err := plansFor(cat, bs, "paladin")
	if err != nil {
		t.Fatal(err)
	}
	sheet := d.View(context.Background())
	b, _ := json.Marshal(map[string]any{"detail": det, "road": map[string]any{"unlocked": unlocked, "locked": locked, "paused": paused}, "plans": pv, "sheet": sheet})
	dir := t.TempDir()
	js, _ := webFS.ReadFile("web/buildcards.js")
	os.WriteFile(filepath.Join(dir, "data.json"), b, 0o600)
	os.WriteFile(filepath.Join(dir, "buildcards.cjs"), js, 0o600)
	sj, _ := webFS.ReadFile("web/sheet.js")
	os.WriteFile(filepath.Join(dir, "sheet.cjs"), sj, 0o600)
	for _, f := range []string{"nav_dom.cjs", "buildcards_test.cjs", "choosesheet_dom.txt"} {
		src, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil && f != "choosesheet_dom.txt" {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, f), src, 0o600)
	}
	cmd := exec.Command(node, filepath.Join(dir, "buildcards_test.cjs"), dir)
	if os.Getenv("UPDATE") != "" {
		cmd.Env = append(os.Environ(), "UPDATE="+filepath.Join("testdata", "buildcards_dom.txt"))
		cmd.Dir, _ = os.Getwd()
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var res struct{ Fails []string }
	if err := json.Unmarshal(out[strings.Index(string(out), "{"):], &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, f := range res.Fails {
		t.Error(f)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "choosesheet_dom.got")); err == nil {
		t.Logf("got:\n%s", got)
	}
}

// web/planband.js in a stub DOM (node, skipped without it, card uiplanpage): the band for each state, the link, the quiet band and the
// mount loop, over the desk's real road JSON of a locked hero with Auto-spend on and off.
func TestPlanBandDOM(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	rows := []points.PreviewRow{}
	for _, l := range []int{2, 4, 6, 12, 14, 18, 30} {
		rows = append(rows, points.PreviewRow{Clvl: l, Skills: []points.PreviewSkill{{Skill: "Might", Points: 1}}, Stats: map[string]int{"vit": 5}})
	}
	d := points.NewDesk(points.Config{
		Hero: "Testy", Dir: t.TempDir(),
		Builds: func() []points.BuildInfo {
			return []points.BuildInfo{{Name: "paladin-normal30", Label: "x", Class: "paladin", Tier: points.BuildSupported, Preview: rows}}
		},
		Player: func() *d2.Player { return &d2.Player{Class: d2.Paladin, Level: 14, SkillPoints: 1, Gold: 1240} },
	})
	if r := d.SetBuild("paladin-normal30", false); !r.OK {
		t.Fatalf("lock: %+v", r)
	}
	locked := d.BuildView().Road
	// no game behind the fixture desk: the desk reports Blocked; the band is drawn for on plan (the mapping is points' road_test)
	locked.Status = points.RoadStatus{Code: points.StatusOnPlan, Label: "On plan", Reason: "The bot is spending your points from the plan."}
	if r := d.SetAutoSpend(false, locked.AutoSpend.Rev); !r.OK {
		t.Fatalf("pause: %+v", r)
	}
	b, _ := json.Marshal(map[string]any{"locked": locked, "paused": d.BuildView().Road})
	dir := t.TempDir()
	js, _ := webFS.ReadFile("web/planband.js")
	os.WriteFile(filepath.Join(dir, "planband.cjs"), js, 0o600)
	os.WriteFile(filepath.Join(dir, "planband.json"), b, 0o600)
	for _, f := range []string{"nav_dom.cjs", "planband_test.cjs"} {
		src, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, f), src, 0o600)
	}
	out, err := exec.Command(node, filepath.Join(dir, "planband_test.cjs"), dir).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var res struct{ Fails []string }
	if err := json.Unmarshal(out[strings.Index(string(out), "{"):], &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, f := range res.Fails {
		t.Error(f)
	}
}

// web/sheet.js in a stub DOM (node, skipped without it): roles, focus, Tab wrap, Escape, backdrop, notice, ask.
func TestSheetDOM(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	sj, _ := webFS.ReadFile("web/sheet.js")
	os.WriteFile(filepath.Join(dir, "sheet.cjs"), sj, 0o600)
	for _, f := range []string{"nav_dom.cjs", "sheet_test.cjs"} {
		src, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, f), src, 0o600)
	}
	out, err := exec.Command(node, filepath.Join(dir, "sheet_test.cjs"), dir).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var res struct{ Fails []string }
	if err := json.Unmarshal(out[strings.Index(string(out), "{"):], &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, f := range res.Fails {
		t.Error(f)
	}
}
