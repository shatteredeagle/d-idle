package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/sweep"
)

func TestSweepCheckAndCoverageMD(t *testing.T) {
	var b bytes.Buffer
	if err := cmdSweep([]string{"check"}, &b); err != nil || !strings.Contains(b.String(), "sweep check ok") {
		t.Fatalf("%v %s", err, b.String())
	}
	out := filepath.Join(t.TempDir(), "cov.md")
	if err := cmdSweep([]string{"coverage-md", "-out", out}, &b); err != nil {
		t.Fatal(err)
	}
	if md, _ := os.ReadFile(out); !strings.Contains(string(md), "## Quests") {
		t.Errorf("coverage md: %s", md)
	}
}

// The generated rows load through the same loader `d2scenario run` uses, for both classes, and carry the seeds.
func TestSweepGenLoadsForBothClasses(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	if err := cmdSweep([]string{"gen", "-out", dir, "-class", "all", "-seeds", "700,701"}, &b); err != nil {
		t.Fatal(err)
	}
	scs, err := scenario.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, sg, _ := sweep.Load()
	supported := 0
	for _, g := range sg.Segments {
		if g.Status == "supported" {
			supported++
		}
	}
	if len(scs) != supported*2 {
		t.Fatalf("%d rows for %d supported segments x 2 classes", len(scs), supported)
	}
	for _, s := range scs {
		if len(s.Matrix.Seeds) != 2 || s.Pre.HeroProfile != "played" {
			t.Errorf("%s: %+v", s.ID, s.Matrix)
		}
	}
}

func TestPickWindow(t *testing.T) {
	all := make([]int64, 100)
	for i := range all {
		all[i] = int64(700 + i)
	}
	a, b := pickWindow(all, 20, -1, 100), pickWindow(all, 20, -1, 101)
	if len(a) != 20 || a[0] == b[0] {
		t.Errorf("two nights share a window: %v %v", a[0], b[0])
	}
	if pickWindow(all, 20, -1, 100)[0] != pickWindow(all, 20, -1, 105)[0] {
		t.Error("the window set must repeat after len/n nights")
	}
	if got := pickWindow(all, 100, -1, 5); len(got) != 100 {
		t.Errorf("weekly takes all: %d", len(got))
	}
	if got := pickWindow(all, 20, 3, 0); got[0] != 760 {
		t.Errorf("window 3 starts at %d", got[0])
	}
}

func TestSweepSeedsFileNeedsRegistration(t *testing.T) {
	p := filepath.Join(t.TempDir(), "h.json")
	os.WriteFile(p, []byte(`{"seeds":[1]}`), 0o644)
	if _, err := sweepSeeds(p); err == nil {
		t.Error("a file without the sweeps key was accepted")
	}
	os.WriteFile(p, []byte(`{"sweeps":{"seeds":[700,701]}}`), 0o644)
	if s, err := sweepSeeds(p); err != nil || len(s) != 2 {
		t.Errorf("%v %v", s, err)
	}
}

// fakeRunner stands in for `d2scenario run`: seed 700 logs the goal line and then hangs until the sweep stops it, seed 701 fails
// with a navigation error, seed 702 dies without a result.
const fakeRunner = `
out=""; seed=""; id=""; cls=""
while [ $# -gt 0 ]; do case "$1" in -out) out=$2; shift;; -seed) seed=$2; shift;; -id) id=$2; shift;; -class) cls=$2; shift;; esac; shift; done
base="$out/${id}_${cls}_${seed}"
case "$seed" in
 700) echo '{"time":"2026-12-04T02:33:18.3Z","level":"INFO","msg":"Quest done: den_of_evil"}' > "$base.bot.log"
      trap 'echo "{\"version\":\"didle.scenario-result/1\",\"id\":\"$id\",\"class\":\"$cls\",\"seed\":$seed,\"status\":\"BLOCKED\",\"reason\":\"stopped by request\",\"virtual_min\":30,\"budget_min\":90}" > "$base.json"; exit 0' TERM
      while true; do sleep 1; done;;
 701) echo '{"time":"2026-12-04T02:33:18.3Z","level":"WARN","msg":"action failed","what":"travel to Cathedral","err":"nav: no exit to that level: level 28 from 27"}' > "$base.bot.log"
      echo "{\"version\":\"didle.scenario-result/1\",\"id\":\"$id\",\"class\":\"$cls\",\"seed\":$seed,\"status\":\"RED\",\"reason\":\"log_line\",\"virtual_min\":85,\"budget_min\":90,\"taps\":[\"start den\"]}" > "$base.json";;
 *) exit 1;;
esac
`

func TestSweepRunWithFakeRunner(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a few seconds (the goal watcher polls every 2 s)")
	}
	root := t.TempDir()
	script := filepath.Join(root, "fake.sh")
	if err := os.WriteFile(script, []byte(fakeRunner), 0o755); err != nil {
		t.Fatal(err)
	}
	args := []string{"run", "-root", root, "-id", "a1.den", "-seeds", "700,701,702", "-parallel", "3", "-date", "2026-12-05", "-runner", "sh " + script}
	var b bytes.Buffer
	if err := cmdSweep(args, &b); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	want := map[string]string{"700": "done", "701": "nav", "702": "harness"}
	for seed, cls := range want {
		var o sweep.Outcome
		if err := readJSON(filepath.Join(root, "2026-12-05", "a1.den", "Paladin", "s"+seed, "outcome.json"), &o); err != nil {
			t.Fatal(err)
		}
		if o.Result != cls {
			t.Errorf("seed %s: %s (%s), want %s", seed, o.Result, o.Detail, cls)
		}
	}
	for _, f := range []string{"results.json", "report.md"} {
		if _, err := os.Stat(filepath.Join(root, "2026-12-05", f)); err != nil {
			t.Error(err)
		}
	}
	tb, _ := os.ReadFile(filepath.Join(root, "trend.jsonl"))
	var tl sweep.TrendLine
	if err := json.Unmarshal(bytes.TrimSpace(tb), &tl); err != nil || tl.N != 2 || tl.Done != 1 || tl.Void != 1 || tl.Failed["nav"] != 1 {
		t.Errorf("trend %s (%v)", tb, err)
	}
	// resume: the judged runs are kept, only the harness run (702) is run again
	b.Reset()
	if err := cmdSweep(args, &b); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(b.String(), "resume:"); n != 2 {
		t.Errorf("resumed %d runs, want 2:\n%s", n, b.String())
	}
	if tb2, _ := os.ReadFile(filepath.Join(root, "trend.jsonl")); strings.Count(string(tb2), "\n") != 1 {
		t.Errorf("a resumed night must replace its trend row, not add one:\n%s", tb2)
	}
}

func TestSweepRunRefusesUnregisteredSeedsAndUnsupported(t *testing.T) {
	root := t.TempDir()
	var b bytes.Buffer
	if err := cmdSweep([]string{"run", "-root", root, "-seeds-file", filepath.Join(root, "nope.json"), "-dry-run", "-id", "a1.den"}, &b); err == nil {
		t.Error("run without registered seeds went ahead")
	}
	b.Reset()
	if err := cmdSweep([]string{"run", "-root", root, "-seeds", "700", "-dry-run", "-id", "a1.den,a2.duriel"}, &b); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "a2.duriel is UNSUPPORTED") || !strings.Contains(b.String(), "DRY RUN: 1 runs") {
		t.Errorf("%s", b.String())
	}
}

// ingest classifies the results of a plain `d2scenario run` (the Mac lab path): a run stopped after its split is done.
func TestSweepIngest(t *testing.T) {
	from, root := t.TempDir(), t.TempDir()
	put := func(seed int64, status, reason, log string) {
		r := scenario.Result{Version: scenario.ResultVersion, Run: scenario.Run{ID: "sweep.a1.den.paladin", Class: "Paladin", Seed: seed}, Status: status, Reason: reason, VirtualMin: 40, BudgetMin: 90}
		b, _ := json.Marshal(r)
		base := filepath.Join(from, "sweep.a1.den.paladin_Paladin_"+strconv.FormatInt(seed, 10))
		os.WriteFile(base+".json", b, 0o644)
		os.WriteFile(base+".bot.log", []byte(log), 0o644)
	}
	put(700, scenario.Blocked, "stopped by request after split den (D2SCEN_STOP_AFTER_SPLIT): not judged", "")
	put(701, scenario.Red, "log_line", `{"time":"2026-12-04T02:33:18.3Z","level":"WARN","msg":"action failed","what":"x","err":"nav: no exit to that level"}`+"\n")
	put(702, scenario.Blocked, "setup not buildable", "")
	var b bytes.Buffer
	if err := cmdSweep([]string{"ingest", "-root", root, "-from", from, "-date", "2026-12-05"}, &b); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	for seed, want := range map[string]string{"700": "done", "701": "nav", "702": "harness"} {
		var o sweep.Outcome
		if err := readJSON(filepath.Join(root, "2026-12-05", "a1.den", "Paladin", "s"+seed, "outcome.json"), &o); err != nil || o.Result != want {
			t.Errorf("seed %s: %+v %v, want %s", seed, o, err, want)
		}
	}
}
