package lanes

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"sort"
	"strings"
	"testing"
)

// mayImport is the layering of docs/research/lanes-proposal-2026-12-14.md
// section 4 (core, then hero and bot, then api, with lab on top), widened for
// the hero/bot split of ADR 0045 where both lanes call each other's packages.
// A lane missing from the table (ui, board, commons, decomp) is not checked.
var mayImport = map[string][]string{
	"core": {"core"},
	"hero": {"hero", "bot", "core"},
	"bot":  {"bot", "hero", "core"},
	"api":  {"api", "bot", "hero", "core"},
	"lab":  {"lab", "api", "bot", "hero", "core"},
	"ship": {"ship", "core"},
	"ops":  {"ops", "core"},
}

type rule struct{ prefix, lane string }

// pkg is one production package: its path relative to the module and the
// module-relative internal/ packages it imports (tests excluded).
type pkg struct {
	path    string
	imports []string
}

// loadRules reads the lane manifest; the longest matching prefix wins.
func loadRules(t *testing.T, file string) []rule {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rules []rule
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fl := strings.Split(line, "\t")
		if len(fl) >= 2 {
			rules = append(rules, rule{fl[0], fl[1]})
		}
	}
	return sortRules(rules)
}

func sortRules(rules []rule) []rule {
	sort.SliceStable(rules, func(i, j int) bool { return len(rules[i].prefix) > len(rules[j].prefix) })
	return rules
}

// laneOf maps a package to a lane by its directory. Per-file overrides in the
// manifest (knob files) are ignored: an import edge belongs to a package.
func laneOf(rules []rule, dir string) string {
	p := dir + "/"
	for _, r := range rules {
		if p == r.prefix || (strings.HasSuffix(r.prefix, "/") && strings.HasPrefix(p, r.prefix)) {
			return r.lane
		}
	}
	return ""
}

func allowed(from, to string) bool {
	if from == to {
		return true
	}
	list, ok := mayImport[from]
	if !ok {
		return true
	}
	for _, l := range list {
		if l == to {
			return true
		}
	}
	return false
}

// findViolations returns the "from -> to" edges between internal/ packages that
// the layering forbids, sorted.
func findViolations(rules []rule, pkgs []pkg) []string {
	known := map[string]bool{}
	for _, p := range pkgs {
		known[p.path] = true
	}
	var out []string
	for _, p := range pkgs {
		if !strings.HasPrefix(p.path, "internal/") {
			continue
		}
		from := laneOf(rules, p.path)
		for _, im := range p.imports {
			if !known[im] {
				continue
			}
			if to := laneOf(rules, im); !allowed(from, to) {
				out = append(out, p.path+" -> "+im)
			}
		}
	}
	sort.Strings(out)
	return out
}

// diff compares violations with the allow list. new are edges not allowed,
// stale are allow lines that no longer match an edge.
func diff(found, allow []string) (newEdges, stale []string) {
	in := map[string]bool{}
	for _, a := range allow {
		in[a] = true
	}
	seen := map[string]bool{}
	for _, f := range found {
		seen[f] = true
		if !in[f] {
			newEdges = append(newEdges, f)
		}
	}
	for _, a := range allow {
		if !seen[a] {
			stale = append(stale, a)
		}
	}
	return
}

func readAllow(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out
}

func listPackages(t *testing.T) []pkg {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go tool not on PATH")
	}
	mod, err := exec.Command("go", "list", "-m").Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	prefix := strings.TrimSpace(string(mod)) + "/"
	cmd := exec.Command("go", "list", "-json=ImportPath,Imports", "../../internal/...")
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	var out []pkg
	for dec.More() {
		var j struct {
			ImportPath string
			Imports    []string
		}
		if err := dec.Decode(&j); err != nil {
			t.Fatal(err)
		}
		p := pkg{path: strings.TrimPrefix(j.ImportPath, prefix)}
		for _, im := range j.Imports {
			if strings.HasPrefix(im, prefix) {
				p.imports = append(p.imports, strings.TrimPrefix(im, prefix))
			}
		}
		out = append(out, p)
	}
	return out
}

// TestImportLayering fails on a new forbidden import edge and on an allow line
// that no longer matches, so imports-allow.txt only shrinks.
func TestImportLayering(t *testing.T) {
	rules := loadRules(t, "lanes.tsv")
	found := findViolations(rules, listPackages(t))
	newEdges, stale := diff(found, readAllow(t, "imports-allow.txt"))
	for _, e := range newEdges {
		t.Errorf("forbidden import edge %s (%s may import %v); remove it, do not allow-list it", e, laneOf(rules, strings.SplitN(e, " -> ", 2)[0]), mayImport[laneOf(rules, strings.SplitN(e, " -> ", 2)[0])])
	}
	for _, s := range stale {
		t.Errorf("stale line in imports-allow.txt: %q no longer exists, delete it", s)
	}
}

func TestViolationDetection(t *testing.T) {
	rules := sortRules([]rule{{"internal/", "bot"}, {"internal/mem/", "core"}, {"internal/watch/", "api"}})
	pkgs := []pkg{
		{"internal/mem", []string{"internal/watch"}},
		{"internal/watch", []string{"internal/mem"}},
		{"internal/bot", []string{"internal/watch", "internal/mem"}},
	}
	got := findViolations(rules, pkgs)
	want := []string{"internal/bot -> internal/watch", "internal/mem -> internal/watch"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
	n, s := diff(got, []string{"internal/bot -> internal/watch", "internal/gone -> internal/x"})
	if len(n) != 1 || n[0] != "internal/mem -> internal/watch" {
		t.Errorf("new edges %v", n)
	}
	if len(s) != 1 || s[0] != "internal/gone -> internal/x" {
		t.Errorf("stale %v", s)
	}
}
