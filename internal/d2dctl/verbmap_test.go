package d2dctl

// The wire verb map (card dxverbmap, plan docs/research/devctl-exit-plan-2026-12-19.md section 2): every verb word the
// Go client in this package can send has one row in data/d2dverbs/verbs.json, with the plan's family number, the d2d
// gate flag, whether the app preset ships it, who could own it after devctl, and how many Go files outside this
// package use it. The test only reads source; nothing is sent and no behaviour is checked.
//
//	go test -p 1 ./internal/d2dctl -run TestVerbMap            check rows against the source
//	go test -p 1 ./internal/d2dctl -run TestVerbMap -update   refresh the `callers` counts (also lists verbs sent only
//	                                                           from outside this package; add them by hand)

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/apppreset"
)

var updateVerbMap = flag.Bool("update", false, "rewrite the callers counts in data/d2dverbs/verbs.json")

const verbMapPath = "../../data/d2dverbs/verbs.json"

type verbRow struct {
	Verb    string `json:"verb"`
	Family  int    `json:"family"`
	Gate    string `json:"gate"`
	Shipped bool   `json:"shipped"`
	Home    string `json:"home"`
	Option  string `json:"option"`
	Callers int    `json:"callers"`
	// From names the head the source collects for a verb whose last word is built at run time (item imbue|socket
	// personalize come out of "item "+service); empty means the row's own name is collected.
	From string `json:"from,omitempty"`
	// OutsideOnly marks a verb this package never sends: another package sends it through Client.Do.
	OutsideOnly bool   `json:"outside_only,omitempty"`
	Note        string `json:"note,omitempty"`
}

type notVerb struct {
	Head string `json:"head"`
	Why  string `json:"why"`
}

type verbFile struct {
	Doc      []string  `json:"_doc"`
	NotVerbs []notVerb `json:"not_verbs"`
	Verbs    []verbRow `json:"verbs"`
}

var (
	verbGates   = []string{"none", "--item-verbs", "--vault-verbs", "--vault-pay", "--read-combat", "--lab-verbs", "--lockstep", "--respec-verb"}
	verbOptions = []string{"RH", "UP", "FK", "OWN"}
	verbWord    = regexp.MustCompile(`^[a-z][a-z-]*$`)
	// sendWrappers are the functions whose string arguments end up on the wire.
	sendWrappers = map[string]bool{"Do": true, "ok": true, "dbg": true, "Debug": true, "itemVerb": true, "vaultRecords": true,
		"vaultOne": true, "worldDo": true, "run": true, "WriteString": true}
	// lineVars are the local variables that hold a request line while it is built.
	lineVars = map[string]bool{"line": true, "verb": true, "parts": true, "args": true}
)

// verbHead turns the leading literal of a request line into the verb name: at most two lowercase words after an optional
// "debug" ("debug states set", "cmd belt", "dump"). "" when the literal does not start like a verb.
func verbHead(lit string, debug bool) string {
	var words []string
	for _, w := range strings.Fields(lit) {
		if !verbWord.MatchString(w) {
			break
		}
		words = append(words, w)
	}
	if len(words) == 0 || strings.HasPrefix(lit, " ") {
		return ""
	}
	if words[0] == "debug" {
		debug = true
		words = words[1:]
		if len(words) == 0 {
			return ""
		}
	}
	if len(words) > 2 {
		words = words[:2]
	}
	if debug {
		words = append([]string{"debug"}, words...)
	}
	return strings.Join(words, " ")
}

// leadLit is the leftmost string literal of an expression: "a" + x, fmt.Sprintf("a %d", x) and "a" give "a".
func leadLit(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return leadLit(x.X)
		}
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Sprintf" && len(x.Args) > 0 {
			return leadLit(x.Args[0])
		}
	case *ast.CompositeLit: // []string{fmt.Sprintf("mon set %d", u)}
		if len(x.Elts) > 0 {
			return leadLit(x.Elts[0])
		}
	}
	return "", false
}

// debugLits joins the literal words of a Debug(ctx, "quest", "7", "show") call, from the first literal to the first other argument.
func debugLits(args []ast.Expr) string {
	var lits []string
	for _, a := range args {
		s, ok := leadLit(a)
		if !ok {
			if len(lits) > 0 {
				break
			}
			continue
		}
		lits = append(lits, s)
	}
	return strings.Join(lits, " ")
}

func callName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.SelectorExpr:
		return f.Sel.Name
	case *ast.Ident:
		return f.Name
	}
	return ""
}

// collectVerbs maps each verb head found in the non-test files of dir to the functions that send it.
func collectVerbs(t testing.TB, dir string) map[string][]string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(i fs.FileInfo) bool { return !strings.HasSuffix(i.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string][]string{}
	add := func(head, fn string) {
		if head != "" && !slices.Contains(found[head], fn) {
			found[head] = append(found[head], fn)
		}
	}
	for _, p := range pkgs {
		for path, f := range p.Files {
			debugFile := filepath.Base(path) == "debug_skills.go" // SkillDebug.run prefixes "debug "
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.CallExpr:
						name := callName(x)
						if !sendWrappers[name] {
							return true
						}
						debug := name == "Debug" || name == "dbg" || (name == "run" && debugFile)
						if name == "Debug" { // Debug(ctx, "quest", "7", "show"): the leading literal words
							add(verbHead(debugLits(x.Args), debug), fd.Name.Name)
							return true
						}
						for _, a := range x.Args {
							if s, ok := leadLit(a); ok {
								add(verbHead(s, debug), fd.Name.Name)
							}
						}
					case *ast.AssignStmt:
						for i, l := range x.Lhs {
							if id, ok := l.(*ast.Ident); ok && lineVars[id.Name] && i < len(x.Rhs) {
								if s, ok := leadLit(x.Rhs[i]); ok {
									add(verbHead(s, debugFile || id.Name == "args"), fd.Name.Name)
								}
							}
						}
					case *ast.ValueSpec: // CheckpointVerbs-style tables are package vars, handled below
					}
					return true
				})
			}
			for _, d := range f.Decls { // the journal's checkpoint reads
				gd, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range gd.Specs {
					if vs, ok := s.(*ast.ValueSpec); ok && len(vs.Names) == 1 && vs.Names[0].Name == "CheckpointVerbs" && len(vs.Values) == 1 {
						if cl, ok := vs.Values[0].(*ast.CompositeLit); ok {
							for _, e := range cl.Elts {
								if s, ok := leadLit(e); ok {
									add(verbHead(s, false), "CheckpointVerbs")
								}
							}
						}
					}
				}
			}
		}
	}
	return found
}

func loadVerbFile(t testing.TB) verbFile {
	t.Helper()
	b, err := os.ReadFile(verbMapPath)
	if err != nil {
		t.Fatal(err)
	}
	var vf verbFile
	if err := json.Unmarshal(b, &vf); err != nil {
		t.Fatalf("%s: %v", verbMapPath, err)
	}
	return vf
}

func TestVerbMap(t *testing.T) {
	found := collectVerbs(t, ".")
	vf := loadVerbFile(t)

	skip := map[string]bool{}
	for _, n := range vf.NotVerbs {
		if n.Why == "" {
			t.Errorf("not_verbs %q: say why it is not a verb", n.Head)
		}
		skip[n.Head] = true
		if _, ok := found[n.Head]; !ok {
			t.Errorf("not_verbs %q: no longer collected from the source, remove it", n.Head)
		}
	}

	rows := map[string]verbRow{}
	covered := map[string]bool{}
	for _, r := range vf.Verbs {
		if _, dup := rows[r.Verb]; dup {
			t.Errorf("verb %q has two rows", r.Verb)
		}
		rows[r.Verb] = r
		if r.Family < 1 || r.Family > 23 {
			t.Errorf("verb %q: family %d is not a row of the plan's section 2 (1..23)", r.Verb, r.Family)
		}
		if !slices.Contains(verbGates, r.Gate) {
			t.Errorf("verb %q: gate %q not one of %v", r.Verb, r.Gate, verbGates)
		}
		if !slices.Contains(verbOptions, r.Option) {
			t.Errorf("verb %q: option %q not one of %v", r.Verb, r.Option, verbOptions)
		}
		if r.Home == "" {
			t.Errorf("verb %q: home is empty (a section of the maintainer's plan, `none` or `their fork`)", r.Verb)
		}
		if want := presetAllows(r.Gate); r.Shipped != want {
			t.Errorf("verb %q: shipped=%v but gate %q with the app preset %q means %v", r.Verb, r.Shipped, r.Gate, apppreset.D2DArgs, want)
		}
		head := r.Verb
		if r.From != "" {
			head = r.From
		}
		if r.OutsideOnly {
			continue
		}
		if _, ok := found[head]; !ok {
			t.Errorf("verb %q has a row but no caller in the non-test files of internal/d2dctl (rename or remove the row)", r.Verb)
		}
		covered[head] = true
	}
	for head, fns := range found {
		if skip[head] || covered[head] {
			continue
		}
		t.Errorf("verb %q (sent by %s) has no row in %s: add it, or list it under not_verbs with a reason", head, strings.Join(fns, ", "), verbMapPath)
	}

	if *updateVerbMap {
		counts, outside := callerCounts(t, vf.Verbs, found)
		for i := range vf.Verbs {
			vf.Verbs[i].Callers = counts[vf.Verbs[i].Verb]
		}
		out, err := json.MarshalIndent(vf, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(verbMapPath, append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, o := range outside {
			if _, ok := rows[o]; !ok {
				t.Logf("sent only from outside internal/d2dctl and without a row: %s", o)
			}
		}
	}
}

// presetAllows reports whether the app's d2d arguments switch the gate on (apppreset.D2DArgs).
func presetAllows(gate string) bool {
	return gate == "none" || slices.Contains(strings.Fields(apppreset.D2DArgs), gate)
}

// callerCounts counts, per verb, the non-test Go files outside internal/d2dctl that call a method of this package that sends
// the verb (by method name: S, a same-named method of another type counts too) or hand the verb to a Do or Debug call as a
// literal. It also returns the verbs found only as such literals.
func callerCounts(t testing.TB, rows []verbRow, found map[string][]string) (map[string]int, []string) {
	t.Helper()
	root := filepath.Join("..", "..")
	byMethod := map[string][]string{} // function name -> verbs
	for _, r := range rows {
		head := r.Verb
		if r.From != "" {
			head = r.From
		}
		for _, fn := range found[head] {
			byMethod[fn] = append(byMethod[fn], r.Verb)
		}
	}
	files := map[string]map[string]bool{} // verb -> set of files
	mark := func(verb, file string) {
		if files[verb] == nil {
			files[verb] = map[string]bool{}
		}
		files[verb][file] = true
	}
	outside := map[string]bool{}
	self, _ := filepath.Abs(".")
	fset := token.NewFileSet()
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "node_modules" || n == "ui" || n == "vendor" || n == "testdata" {
				return filepath.SkipDir
			}
			if abs, _ := filepath.Abs(p); abs == self {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				for _, v := range byMethod[x.Sel.Name] {
					mark(v, p)
				}
			case *ast.CallExpr:
				name := callName(x)
				if name != "Do" && name != "Debug" || len(x.Args) < 2 {
					return true
				}
				var head string
				if name == "Debug" {
					head = verbHead(debugLits(x.Args), true)
				} else if s, ok := leadLit(x.Args[1]); ok {
					head = verbHead(s, false)
				}
				if head != "" {
					mark(head, p)
					outside[head] = true
				}
			}
			return true
		})
		return nil
	})
	for _, r := range rows { // an outside_only row may be sent with a built word: "lockstep "+word
		if w, _, ok := strings.Cut(r.Verb, " "); ok && r.OutsideOnly {
			for f := range files[w] {
				mark(r.Verb, f)
			}
		}
	}
	counts := map[string]int{}
	for v, set := range files {
		counts[v] = len(set)
	}
	var only []string
	for h := range outside {
		if _, ok := found[h]; !ok {
			only = append(only, h)
		}
	}
	sort.Strings(only)
	return counts, only
}
