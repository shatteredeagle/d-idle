package snap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
)

func writeResults(t *testing.T, run Meta, id string, tags string, state string) string {
	p := filepath.Join(t.TempDir(), "results.json")
	js := fmt.Sprintf(`{"version":"didle.scenario-result/1","results":[{"id":%q,"class":%q,"seed":%d,"tags":%s%s}]}`, id, run.Class, run.Seed, tags, state)
	if err := os.WriteFile(p, []byte(js), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func earnedSnap(t *testing.T, class, label string) (root string, m Meta, man Manifest) {
	root = t.TempDir()
	m = Meta{Run: "level.fresh-andariel-b_" + class + "_7", Split: "before_andariel", Class: class, Hero: "Pgtest", Clvl: 18, GameMin: 400, Label: label, Seed: 7, ForkPin: "d2d.lab", BotCommit: "abc"}
	man, err := Capture(fakeSave(t, "Pgtest"), root, m, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return root, m, man
}

func TestPromoteTwoClasses(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		root, m, man := earnedSnap(t, class, "EARNED")
		res := writeResults(t, m, "level.fresh-andariel-b", `["EARNED"]`, `,"state":{"writes_after_start":0}`)
		corpus := t.TempDir()
		p, err := Promote(root, man.Key, corpus, "before-andariel-"+strings.ToLower(class), res)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		set, err := scenario.LoadHeroSet(corpus, p.Key)
		if err != nil || set.Class != class || set.Provenance != scenario.ProvLabPlayed || set.Clvl != 18 || set.SourceRun != m.Run {
			t.Fatalf("%s: %+v %v", class, set, err)
		}
		if _, err := scenario.StageHeroSet(corpus, p.Key, t.TempDir()); err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		if _, err := Promote(root, man.Key, corpus, p.Key, res); err == nil || !strings.Contains(err.Error(), "never overwritten") {
			t.Fatalf("%s: overwrote: %v", class, err)
		}
		if !strings.Contains(p.Row(), "writes after start 0") {
			t.Errorf("row: %s", p.Row())
		}
	}
}

func TestPromoteRefusals(t *testing.T) {
	ok := `,"state":{"writes_after_start":0}`
	cases := []struct{ name, label, tags, state, want string }{
		{"cheated label", "CHEATED", `["EARNED"]`, ok, "EARNED, lab-played"},
		{"writes after start", "EARNED", `["EARNED"]`, `,"state":{"writes_after_start":3}`, "writes after start: 3"},
		{"writes not recorded", "EARNED", `["EARNED"]`, `,"state":{}`, "records no writes_after_start"},
		{"no state", "EARNED", `["EARNED"]`, ``, "records no writes_after_start"},
		{"not tagged earned", "EARNED", `[]`, ok, "not tagged EARNED"},
		{"gear tier tag", "EARNED", `["EARNED","gear_tier=T10"]`, ok, "not a played hero"},
		{"cheated tag", "EARNED", `["EARNED","CHEATED"]`, ok, "not a played hero"},
	}
	for _, c := range cases {
		root, m, man := earnedSnap(t, "Paladin", c.label)
		res := writeResults(t, m, "level.fresh-andariel-b", c.tags, c.state)
		corpus := t.TempDir()
		_, err := Promote(root, man.Key, corpus, "k", res)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if ents, _ := os.ReadDir(corpus); len(ents) != 0 {
			t.Errorf("%s: left files in the corpus", c.name)
		}
	}
	root, m, man := earnedSnap(t, "Paladin", "EARNED")
	res := writeResults(t, m, "level.fresh-andariel-b", `["EARNED"]`, `,"state":{"writes_after_start":0}`)
	if _, err := Promote(root, man.Key, t.TempDir(), "k", ""); err == nil || !strings.Contains(err.Error(), "results.json is required") {
		t.Errorf("no results file: %v", err)
	}
	other := writeResults(t, m, "some.other.row", `["EARNED"]`, `,"state":{"writes_after_start":0}`)
	if _, err := Promote(root, man.Key, t.TempDir(), "k", other); err == nil || !strings.Contains(err.Error(), "is not in") {
		t.Errorf("run missing from results: %v", err)
	}
	if _, err := Promote(root, man.Key, t.TempDir(), "Bad Key", res); err == nil {
		t.Error("accepted a bad corpus key")
	}
	// The work tree is built here so the test does not depend on a .git above the package (the gate host has none).
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	repo := t.TempDir()
	if out, err := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if _, err := Promote(root, man.Key, repo, "k", res); err == nil || !strings.Contains(err.Error(), "git work tree") {
		t.Errorf("corpus in the repo: %v", err)
	}
	os.WriteFile(filepath.Join(root, man.Key, "shared.d2x"), []byte("tampered"), 0o600)
	if _, err := Promote(root, man.Key, t.TempDir(), "k", res); err == nil {
		t.Error("promoted a snapshot whose file changed")
	}
}

func writeLedger(t *testing.T, lines ...string) string {
	p := filepath.Join(t.TempDir(), "ledger.jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func ledgerLine(m Meta, id, setup, label, tags, writes string) string {
	return fmt.Sprintf(`{"v":1,"scenario":%q,"class":%q,"seed":%d,"setup":%q,"setup_tags":%s,"run_label":%q%s}`, id, m.Class, m.Seed, setup, tags, label, writes)
}

func TestPromoteLedger(t *testing.T) {
	const id = "level.fresh-andariel-b"
	w0 := `,"writes_after_start":0`
	cases := []struct {
		name  string
		lines func(m Meta) []string
		want  string // "" = accepted
	}{
		{"earned zero writes", func(m Meta) []string { return []string{ledgerLine(m, id, "EARNED", "Earned", `["EARNED"]`, w0)} }, ""},
		{"cheated", func(m Meta) []string {
			return []string{ledgerLine(m, id, "CHEATED", "Unverified", `["CHEATED"]`, w0)}
		}, "not a played hero"},
		{"write after start", func(m Meta) []string {
			return []string{ledgerLine(m, id, "EARNED", "Unverified", `["EARNED"]`, `,"writes_after_start":2`)}
		}, "writes after start: 2"},
		{"count not recorded", func(m Meta) []string { return []string{ledgerLine(m, id, "EARNED", "Earned", `["EARNED"]`, ``)} }, "records no writes_after_start"},
		{"unverified label", func(m Meta) []string { return []string{ledgerLine(m, id, "EARNED", "Unverified", `["EARNED"]`, w0)} }, "run_label"},
		{"no label", func(m Meta) []string { return []string{ledgerLine(m, id, "EARNED", "", `["EARNED"]`, w0)} }, "run_label"},
		{"dirty tree", func(m Meta) []string {
			return []string{strings.Replace(ledgerLine(m, id, "EARNED", "Earned", `["EARNED"]`, w0), `"v":1`, `"v":1,"bot_dirty":true`, 1)}
		}, "dirty"},
		{"other run only", func(m Meta) []string { return []string{ledgerLine(m, "other", "EARNED", "Earned", `["EARNED"]`, w0)} }, "not in the ledger"},
		{"one bad line among good", func(m Meta) []string {
			return []string{ledgerLine(m, id, "EARNED", "Earned", `["EARNED"]`, w0), ledgerLine(m, id, "EARNED", "Earned", `["EARNED"]`, `,"writes_after_start":1`)}
		}, "writes after start: 1"},
	}
	for _, c := range cases {
		root, m, man := earnedSnap(t, "Sorceress", "EARNED")
		corpus := t.TempDir()
		_, err := PromoteFrom(root, man.Key, corpus, "k", Provenance{Ledger: writeLedger(t, c.lines(m)...)})
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if ents, _ := os.ReadDir(corpus); len(ents) != 0 {
			t.Errorf("%s: left files in the corpus", c.name)
		}
	}
	root, _, man := earnedSnap(t, "Sorceress", "EARNED")
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{Ledger: filepath.Join(t.TempDir(), "none.jsonl")}); err == nil || !strings.Contains(err.Error(), "no ledger") {
		t.Errorf("missing ledger: %v", err)
	}
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{Ledger: "x", Results: "y"}); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("both: %v", err)
	}
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{}); err == nil || !strings.Contains(err.Error(), "required") {
		t.Errorf("neither: %v", err)
	}
}

func stoppedLine(m Meta, id, tags, extra string) string {
	return fmt.Sprintf(`{"v":1,"scenario":%q,"class":%q,"seed":%d,"verdict":"VOID","setup":"EARNED","setup_tags":%s,"bot_commit":"abc123","run_label":"Unverified","reason":"writes after start: 0"%s}`, id, m.Class, m.Seed, tags, extra)
}

func TestPromoteStopped(t *testing.T) {
	const id = "level.fresh-andariel-b"
	start := func(m Meta) string {
		return `{"time":"2026-12-22T10:00:00Z","actor":"x","kind":"runstart","reason":"r","success":true,"run":"` + m.Run + `"}`
	}
	write := `{"time":"2026-12-22T10:01:00Z","actor":"x","kind":"set-gold","reason":"r","success":true}`
	good := func(m Meta) string { return stoppedLine(m, id, `["EARNED"]`, "") }
	cases := []struct {
		name   string
		ledger func(m Meta) string
		cheats func(m Meta) []string // nil: no cheats file
		want   string
	}{
		{"void run, runstart only", good, func(m Meta) []string { return []string{start(m)} }, ""},
		{"write after runstart", good, func(m Meta) []string { return []string{start(m), write} }, "after runstart"},
		{"two runstart lines", good, func(m Meta) []string { return []string{start(m), start(m)} }, "after runstart"},
		{"no runstart", good, func(m Meta) []string { return []string{`{"kind":"setup-copy"}`} }, "exactly one runstart"},
		{"write before runstart", good, func(m Meta) []string { return []string{write, start(m)} }, "before runstart"},
		{"missing cheats file", good, nil, "no cheats file"},
		{"cheated tag", func(m Meta) string { return stoppedLine(m, id, `["EARNED","CHEATED"]`, "") }, func(m Meta) []string { return []string{start(m)} }, "not a played hero"},
		{"gear tag", func(m Meta) string { return stoppedLine(m, id, `["EARNED","SETUP-EQUIPPED"]`, "") }, func(m Meta) []string { return []string{start(m)} }, "not a played hero"},
		{"dirty tree", func(m Meta) string { return stoppedLine(m, id, `["EARNED"]`, `,"bot_dirty":true`) }, func(m Meta) []string { return []string{start(m)} }, "dirty"},
		{"no bot commit", func(m Meta) string { return strings.Replace(good(m), `"bot_commit":"abc123"`, `"bot_commit":""`, 1) }, func(m Meta) []string { return []string{start(m)} }, "bot_commit"},
		{"setup not earned", func(m Meta) string { return strings.Replace(good(m), `"setup":"EARNED"`, `"setup":"CHEATED"`, 1) }, func(m Meta) []string { return []string{start(m)} }, "not EARNED"},
		{"judged run belongs on -ledger", func(m Meta) string {
			return strings.Replace(strings.Replace(good(m), "Unverified", "Earned", 1), "VOID", "GREEN", 1)
		}, func(m Meta) []string { return []string{start(m)} }, "already labelled"},
	}
	for _, c := range cases {
		root, m, man := earnedSnap(t, "Sorceress", "EARNED")
		dir := t.TempDir()
		led := filepath.Join(dir, "ledger.jsonl")
		os.WriteFile(led, []byte(c.ledger(m)+"\n"), 0o600)
		prov := Provenance{Stopped: led}
		if c.cheats != nil {
			// derived from the run folder: <run>.cheats.jsonl beside the ledger
			os.WriteFile(filepath.Join(dir, m.Run+".cheats.jsonl"), []byte(strings.Join(c.cheats(m), "\n")+"\n"), 0o600)
		}
		corpus := t.TempDir()
		p, err := PromoteFrom(root, man.Key, corpus, "k", prov)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
				continue
			}
			set, err := scenario.LoadHeroSet(corpus, p.Key)
			if err != nil || !strings.Contains(set.Source, StoppedLabel) || !strings.Contains(set.Source, StoppedNote) {
				t.Errorf("%s: label not recorded: %+v %v", c.name, set, err)
			}
			if EarnedSource(set) == nil {
				t.Errorf("%s: an earned reader accepts a stopped-run set", c.name)
			}
			// the strict path refuses the same ledger: VOID/Unverified, no writes_after_start
			if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k2", Provenance{Ledger: led}); err == nil {
				t.Errorf("%s: strict -ledger accepted the stopped line", c.name)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
		if ents, _ := os.ReadDir(corpus); len(ents) != 0 {
			t.Errorf("%s: left files in the corpus", c.name)
		}
	}
	// explicit -cheats elsewhere; mixing with the strict flags is refused; a strict set is not stopped
	root, m, man := earnedSnap(t, "Sorceress", "EARNED")
	d := t.TempDir()
	led := filepath.Join(d, "ledger.jsonl")
	os.WriteFile(led, []byte(good(m)+"\n"), 0o600)
	ck := filepath.Join(t.TempDir(), "c.jsonl")
	os.WriteFile(ck, []byte(start(m)+"\n"), 0o600)
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{Stopped: led, Cheats: ck}); err != nil {
		t.Errorf("explicit -cheats: %v", err)
	}
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{Stopped: led, Ledger: led, Cheats: ck}); err == nil {
		t.Error("stopped mixed with -ledger")
	}
	if _, err := PromoteFrom(root, man.Key, t.TempDir(), "k", Provenance{Ledger: led, Cheats: ck}); err == nil {
		t.Error("-cheats without -stopped-ledger")
	}
	res := writeResults(t, m, "level.fresh-andariel-b", `["EARNED"]`, `,"state":{"writes_after_start":0}`)
	corpus := t.TempDir()
	if _, err := Promote(root, man.Key, corpus, "strict", res); err != nil {
		t.Fatal(err)
	}
	set, _ := scenario.LoadHeroSet(corpus, "strict")
	if err := EarnedSource(set); err != nil {
		t.Errorf("strict set refused as stopped: %v", err)
	}
}
