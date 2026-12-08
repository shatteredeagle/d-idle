package bot

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Guard for ADR 0035 (docs/design/mode-keyed-variables-2026-12-07.md section 4, item 4): the mode is a key into data, not a branch.
// The hardcore flag of the bot config may be read only where the consequence differs (no corpse run, no gold sweep), where the mode is
// resolved once (mode.go) and where the death line names the mode (deathlog.go, display only). Any other read is a new branch on the mode.
var hardcoreReadAllowed = map[string]bool{
	"internal/bot/death.go":     true,
	"internal/bot/goldsweep.go": true,
	"internal/bot/mode.go":      true,
	"internal/bot/deathlog.go":  true,
}

// hardcoreReads lists every read of a config's Hardcore field in one Go source: `<x>.cfg.Hardcore` and `cfg.Hardcore` (receiver named
// cfg or config). Other structs with a Hardcore field (saves, ladder heroes, character list) are not the bot's tuning and are not matched.
func hardcoreReads(fset *token.FileSet, f *ast.File) []token.Position {
	var out []token.Position
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if x.Sel.Name != "Hardcore" {
				return true
			}
			switch recv := x.X.(type) {
			case *ast.SelectorExpr: // r.cfg.Hardcore, deps.Config.Hardcore
				if n := strings.ToLower(recv.Sel.Name); n == "cfg" || n == "config" {
					out = append(out, fset.Position(x.Pos()))
				}
			case *ast.Ident: // cfg.Hardcore, c.Hardcore on a Config value
				if n := strings.ToLower(recv.Name); n == "cfg" || n == "config" {
					out = append(out, fset.Position(x.Pos()))
				}
			}
		}
		return true
	})
	return out
}

// hardcoreViolations returns the reads of the hardcore flag in files (path to source) outside the allowlist.
func hardcoreViolations(t *testing.T, files map[string]string) []string {
	t.Helper()
	var bad []string
	for path, src := range files {
		if hardcoreReadAllowed[path] {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, p := range hardcoreReads(fset, f) {
			bad = append(bad, p.String())
		}
	}
	return bad
}

func TestHardcoreFlagReadOnlyWhereTheConsequenceDiffers(t *testing.T) {
	files := map[string]string{}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 50 || files["internal/bot/death.go"] == "" {
		t.Fatalf("guard scanned %d files: the walk is broken", len(files))
	}
	for _, v := range hardcoreViolations(t, files) {
		t.Errorf("hardcore flag read outside the consequence allowlist (ADR 0035; make it a mode row, or add the file to hardcoreReadAllowed with the reason): %s", v)
	}
}

// The guard has teeth: a deliberate violation in a fixture is caught, an allowlisted file and an unrelated Hardcore field are not.
func TestHardcoreGuardCatchesAViolation(t *testing.T) {
	bad := `package bot
func (r *Runner) chicken() int { if r.cfg.Hardcore { return 45 }; return 25 }`
	if got := hardcoreViolations(t, map[string]string{"internal/bot/chicken.go": bad}); len(got) != 1 {
		t.Errorf("r.cfg.Hardcore outside the allowlist: want 1 violation, got %v", got)
	}
	bare := `package bot
func f(cfg Config) bool { return cfg.Hardcore }`
	if got := hardcoreViolations(t, map[string]string{"internal/bot/x.go": bare}); len(got) != 1 {
		t.Errorf("cfg.Hardcore: want 1 violation, got %v", got)
	}
	if got := hardcoreViolations(t, map[string]string{"internal/bot/death.go": bad}); len(got) != 0 {
		t.Errorf("allowlisted file flagged: %v", got)
	}
	other := `package ladder
func f(h Hero) bool { return h.Hardcore }`
	if got := hardcoreViolations(t, map[string]string{"internal/ladder/l.go": other}); len(got) != 0 {
		t.Errorf("unrelated Hero.Hardcore flagged: %v", got)
	}
}
