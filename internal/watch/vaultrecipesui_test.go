package watch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Card vaultrecipes: the recipe book sheet in node on a stub DOM (skipped without node).
func TestVaultRecipesUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	js, err := webFS.ReadFile("web/vault-recipes.js")
	if err != nil {
		t.Fatal(err)
	}
	hb, err := os.ReadFile("testdata/vault_recipes.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for n, b := range map[string][]byte{"vault-recipes.mjs": js, "h.mjs": hb} {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(node, filepath.Join(dir, "h.mjs")).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var r struct{ Fails []string }
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, f := range r.Fails {
		t.Error(f)
	}
}

// The script is served with the page's other modules.
func TestVaultRecipesAsset(t *testing.T) {
	rec := httptest.NewRecorder()
	VaultRecipesAsset().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, VaultRecipesScript, nil))
	if rec.Code != 200 || rec.Body.Len() == 0 {
		t.Fatalf("%d %d", rec.Code, rec.Body.Len())
	}
}
