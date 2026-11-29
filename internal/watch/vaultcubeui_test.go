package watch

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Card cubeui: the page helpers of vault-cube.js in node (skipped without it).
func TestVaultCubeUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	files := map[string][]byte{}
	for n, name := range map[string]string{"vault-cube.js": "vault-cube.mjs", "vault-shop.js": "vault-shop.mjs", "vault.js": "vault.mjs", "toast.js": "toast.cjs", "vault-logic.js": "vault-logic.mjs", "vault.json": "vault.json"} {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = []byte(strings.Replace(string(b), "'/watch/vault-logic.js'", "'./vault-logic.mjs'", 1))
	}
	hb, err := os.ReadFile("testdata/vault_cube.mjs")
	if err != nil {
		t.Fatal(err)
	}
	files["h.mjs"] = hb
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(node, filepath.Join(dir, "h.mjs")).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	i := strings.LastIndex(string(out), `{"fails"`) // node may print warnings first
	if i < 0 {
		t.Fatalf("no result line\n%s", out)
	}
	var r struct{ Fails []string }
	if err := json.Unmarshal(out[i:], &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, f := range r.Fails {
		t.Error(f)
	}
}

// No recipe is given away: the module and its texts name no item code and no ingredient (the player discovers them; the
// fork's verb answers).
func TestVaultCubeUINoRecipeHints(t *testing.T) {
	js, err := webFS.ReadFile("web/vault-cube.js")
	if err != nil {
		t.Fatal(err)
	}
	var texts struct{ Cube map[string]any }
	b, _ := webFS.ReadFile("web/vault.json")
	if err := json.Unmarshal(b, &texts); err != nil || texts.Cube == nil {
		t.Fatalf("vault.json cube block: %v", err)
	}
	tb, _ := json.Marshal(texts.Cube)
	code := regexp.MustCompile(`'(g[cfsl][vybgrwk]|r[0-3][0-9]|gz?[cfsl]?[a-z])'`)
	for name, src := range map[string]string{"vault-cube.js": string(js), "vault.json cube": string(tb)} {
		low := strings.ReplaceAll(strings.ToLower(regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(src, "")), "norecipe", "") // comments and the refusal code are not shown
		// "recipe" is allowed since card vaultcubedrawer: the Recipes button opens the book (vault-recipes.js, its own
		// module); the cube itself still names no ingredient and no item.
		for _, w := range []string{"sapphire", "rune", "chipped", "flawed", "amethyst", "topaz"} {
			if strings.Contains(low, w) {
				t.Errorf("%s mentions %q: the cube gives no hints", name, w)
			}
		}
		if m := code.FindString(src); m != "" {
			t.Errorf("%s names an item code %s", name, m)
		}
	}
}

// The module is served with the Vault page.
func TestVaultCubeAsset(t *testing.T) {
	w := httptest.NewRecorder()
	VaultCubeAsset().ServeHTTP(w, httptest.NewRequest("GET", VaultCubeScript, nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "mountCube") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("asset: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	page, _ := webFS.ReadFile("web/vault.html")
	if !strings.Contains(string(page), `src="`+VaultCubeScript+`"`) {
		t.Fatal("vault.html does not load the cube module")
	}
	// the recipe book is imported on the first Recipes press (kept out of the page's asset budget); both Recipes buttons
	// then call window.VaultRecipes.open (vault_cube.mjs)
	js, _ := webFS.ReadFile("web/vault-cube.js")
	if !strings.Contains(string(js), `BOOK_MODULE = '`+VaultRecipesScript+`'`) {
		t.Fatal("vault-cube.js does not import the recipe book module " + VaultRecipesScript)
	}
}
