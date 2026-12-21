package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func classes(hits []Hit) map[string]int {
	m := map[string]int{}
	for _, h := range hits {
		m[h.Class]++
	}
	return m
}

func TestRules(t *testing.T) {
	cases := []struct {
		line  string
		class string // "" = clean
	}{
		{"ssh jesse@orion.lan.birbhub.com", "domain"},
		{"the build host Orion", "machine"},
		{"orion_box and Jade_x", "machine"},
		{"herdr, Forgejo, Unraid", "machine"},
		{"cat /mnt/Omlette/d2lod", "machine"},
		{"Venus is a PC", "machine"},
		{"the Tower is mine", "machine"},
		{"Tower Cellar, Tamoe Highland", ""},
		{"stowerage, jadeite, Onyxia, venusian", ""},
		{"asked Desmond", "person"},
		{"http://192.168.1.20:8897/", "ip"},
		{"10.0.0.5", "ip"},
		{"172.20.1.1", "ip"},
		{"172.32.1.1 and 8.8.8.8", ""},
		{"version 1.10.0.0.1", ""},
		{"/home/alice/code", "homepath"},
		{"/home/<user>/code and $HOME", ""},
		{"/Users/bob", "homepath"},
		{"mail me@example.org", "email"},
		{"Authorization: Bearer abcdefghijklmnop", "secret"},
		{"id 123e4567-e89b-12d3-a456-426614174000", "secret"},
		{"tok Zx9Qw3Er7Ty1Ui5Op2As8Df4Gh6Jk0LzXc", "secret"},
		{"CamelCaseIdentifierWithoutAnyDigitsAtAll", ""},
	}
	for _, c := range cases {
		got := classes(scanText("f", c.line, nil))
		if c.class == "" && len(got) != 0 || c.class != "" && got[c.class] == 0 {
			t.Errorf("%q: got %v, want %q", c.line, got, c.class)
		}
	}
}

func TestSecretNotEchoed(t *testing.T) {
	for _, h := range scanText("f", "Authorization: Bearer abcdefghijklmnop", nil) {
		if h.Text != "" {
			t.Errorf("secret echoed: %+v", h)
		}
	}
}

func TestAllowStrings(t *testing.T) {
	a := parseAllow("# c\nstr noreply@anthropic.com\nstr shatteredeagle\npath docs/x/**\n")
	if n := len(scanText("f", "Co-Authored-By: C <noreply@anthropic.com>", a)); n != 0 {
		t.Errorf("allowed email flagged: %d", n)
	}
	if n := len(scanText("f", "other@anthropic.com", a)); n != 1 {
		t.Errorf("other email hits = %d", n)
	}
	if !a.skipPath("docs/x/y/z.md") || a.skipPath("docs/y.md") {
		t.Error("path allow glob")
	}
}

func TestGlob(t *testing.T) {
	for g, tc := range map[string]map[string]bool{
		"docs/**":           {"docs/a.md": true, "docs/a/b.md": true, "xdocs/a": false},
		"**/*.sh":           {"a.sh": true, "tools/a.sh": true, "tools/a.go": false},
		"tools/*.sh":        {"tools/a.sh": true, "tools/x/a.sh": false},
		"docs/boardhost.md": {"docs/boardhost.md": true, "docs/boardhostXmd": false},
	} {
		for p, want := range tc {
			if globRegexp(g).MatchString(p) != want {
				t.Errorf("glob %q on %q want %v", g, p, want)
			}
		}
	}
}

func TestRunModesAndManifest(t *testing.T) {
	root := t.TempDir()
	w := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755)
		os.WriteFile(filepath.Join(root, p), []byte(s), 0o644)
	}
	w("a.md", "see orion.lan.birbhub.com\n")
	w("priv/b.md", "ssh 192.168.0.1\n")
	w("skip/c.md", "birbhub\n")
	w("clean.md", "nothing here\n")
	w("bin.dat", "birbhub\x00")
	man := &Manifest{Rules: []*ManifestRule{{Glob: "priv/**", Class: Priv}, {Glob: "a.md", Class: Scrub}}}
	for _, r := range man.Rules {
		r.rx = globRegexp(r.Glob)
	}
	rep := run(root, []string{"a.md", "priv/b.md", "skip/c.md", "clean.md", "bin.dat"}, parseAllow("path skip/**"), man, "warn")
	if rep.SkippedPrivate != 1 || rep.SkippedAllowed != 1 || rep.FilesScanned != 2 {
		t.Errorf("counts: %+v", rep)
	}
	if rep.Counts["domain"].Hits != 1 || rep.Counts["machine"].Hits != 1 || rep.ScrubStatus[Scrub] != 1 {
		t.Errorf("class counts: %+v", rep)
	}
	var sb strings.Builder
	rep.print(&sb, true)
	if !strings.Contains(sb.String(), "a.md:1: domain") {
		t.Errorf("output: %s", sb.String())
	}
}

func TestLabPathScopedToProbes(t *testing.T) {
	cases := []struct {
		path, line string
		want       int
	}{
		{"docs/probes/drills/x.txt", "d2drill -sock ~/d2d-lab/slots/0/d2d.sock", 1},
		{"docs/probes/drills/x.txt", "cd ~/labrun/head/code/d2lod-wt/drills9", 1},
		{"docs/probes/drills/x.txt", "d2drill -sock <lab>/slots/0/d2d.sock in <labrun>/code", 0},
		{"docs/probes/drills/x.txt", "ledger ~/.local/share/d2bot/ledger/cheats.jsonl", 0},
		{"docs/d2d-lab.md", "work in ~/d2d-lab/fork", 0},
	}
	for _, c := range cases {
		if got := classes(scanText(c.path, c.line, nil))["labpath"]; got != c.want {
			t.Errorf("%s %q: labpath hits %d, want %d", c.path, c.line, got, c.want)
		}
	}
}

func TestForgottenTowerPhrase(t *testing.T) {
	a := parseAllow("phrase Forgotten Tower\n")
	cases := []struct {
		line string
		want int // machine hits
	}{
		{"Forgotten Tower", 0},
		{"the forgotten tower quest", 0},
		{"FORGOTTEN TOWERS", 0},
		{"forgotten_tower", 0},
		{"Forgotten Tower and the tower box", 1},
		{"tower", 1},
		{"the tower box", 1},
		{"Tower", 1},
		{"Forgotten", 0},
		{"forgotten  tower", 1},
	}
	for _, c := range cases {
		if got := classes(scanText("f", c.line, a))["machine"]; got != c.want {
			t.Errorf("%q: machine hits %d, want %d", c.line, got, c.want)
		}
	}
	if got := classes(scanText("f", "Forgotten Tower", nil))["machine"]; got != 1 {
		t.Errorf("without the allow entry the phrase hits: %d", got)
	}
}

func TestBaseModeScansOnlyChangedFiles(t *testing.T) {
	dir := t.TempDir()
	sh := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh("init", "-q", "-b", "main")
	write("old.txt", "ssh jesse@orion\n") // pre-existing leak on the base
	write("clean.txt", "fine\n")
	sh("add", "-A")
	sh("commit", "-q", "-m", "base")
	sh("checkout", "-q", "-b", "work")
	write("new.txt", "see /home/alice/x\n")
	sh("add", "-A")
	sh("commit", "-q", "-m", "leaky change")
	write("clean.txt", "now Desmond\n") // unstaged edit
	write("staged.txt", "10.0.0.5\n")
	sh("add", "staged.txt")

	scan := func(files []string) map[string]bool {
		rep := run(dir, files, &Allow{}, &Manifest{}, "fail")
		m := map[string]bool{}
		for _, h := range rep.Hits {
			m[h.Path] = true
		}
		return m
	}
	fast, err := changedSince(dir, "main")
	if err != nil {
		t.Fatal(err)
	}
	got := scan(fast)
	for _, f := range []string{"new.txt", "clean.txt", "staged.txt"} {
		if !got[f] {
			t.Errorf("-base mode missed the leak in changed file %s (files %v)", f, fast)
		}
	}
	if got["old.txt"] {
		t.Errorf("-base mode scanned the unchanged file old.txt")
	}
	full, _ := git("-C", dir, "ls-files")
	if !scan(full)["old.txt"] {
		t.Errorf("the full scan must find the pre-existing leak in old.txt")
	}
	// staged mode still works on the same repo
	st, err := git("-C", dir, "diff", "--name-only", "--cached", "--diff-filter=d")
	if err != nil || len(st) != 1 || st[0] != "staged.txt" || !scan(st)["staged.txt"] {
		t.Errorf("staged mode: %v %v", st, err)
	}
}

// TestPhraseAllowSafetyProof (R1 #10): in ONE file, with the real allow list, the game proper noun passes while the bare private
// host token, a private address, a home path and a token next to a domain suffix still fail.
func TestPhraseAllowSafetyProof(t *testing.T) {
	b, err := os.ReadFile("../../docs/process/leakcheck-allow.txt")
	if err != nil {
		t.Fatal(err)
	}
	a := parseAllow(string(b))
	file := strings.Join([]string{
		"The Act 1 boss waits in the Forgotten Tower.", // clean
		"Run it on orion tonight.",                     // machine
		"The box is at 192.168.1.20 now.",              // ip
		"See /home/alice/code for it.",                 // homepath
		"Open orion.lan.birbhub.com:8897.",             // machine and domain
	}, "\n")
	byLine := map[int]map[string]int{}
	for _, h := range scanText("docs/x.md", file, a) {
		if byLine[h.Line] == nil {
			byLine[h.Line] = map[string]int{}
		}
		byLine[h.Line][h.Class]++
	}
	if len(byLine[1]) != 0 {
		t.Errorf("the Forgotten Tower line must pass, got %v", byLine[1])
	}
	for line, class := range map[int]string{2: "machine", 3: "ip", 4: "homepath", 5: "domain"} {
		if byLine[line][class] == 0 {
			t.Errorf("line %d must still hit %s, got %v", line, class, byLine[line])
		}
	}
}

func TestExplainNamesTokenAndFix(t *testing.T) {
	r := &Report{Hits: []Hit{{Path: "docs/x.md", Line: 3, Class: "machine", Text: "orion"}, {Path: "docs/y.md", Line: 1, Class: "secret"}}}
	var sb strings.Builder
	r.explain(&sb, false)
	out := sb.String()
	for _, want := range []string{`docs/x.md:3: machine: "orion"`, "secret-shaped text, not echoed", "reword", "phrase <Name>", "never the bare token"} {
		if !strings.Contains(out, want) {
			t.Errorf("explain output lacks %q:\n%s", want, out)
		}
	}
}
