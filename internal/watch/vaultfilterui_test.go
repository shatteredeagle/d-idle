package watch

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Card vaultfilterbase: the filter panel of vault-filter.js in node with a stub DOM (skipped without node): the base item
// list (collapse, bulk, Mixed, search), the PUT body, an older bot without a list and the migration note.
func TestVaultFilterUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	files := map[string][]byte{}
	for n, name := range map[string]string{"vault-filter.js": "vault-filter.mjs", "vault.json": "vault.json"} {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = b
	}
	hb, err := os.ReadFile("testdata/vault_filter.mjs")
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
	var r struct{ Fails []string }
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, f := range r.Fails {
		t.Error(f)
	}
}

// The module and its style are served with the Vault page, the Always and Never texts are gone and every text the module
// reads exists.
func TestVaultFilterAssets(t *testing.T) {
	h := VaultFilterAsset()
	for path, want := range map[string]string{VaultFilterScript: "text/javascript", VaultFilterStyle: "text/css"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), want) || w.Body.Len() == 0 {
			t.Errorf("%s: %d %q", path, w.Code, w.Header().Get("Content-Type"))
		}
	}
	b, err := webFS.ReadFile("web/vault.json")
	if err != nil {
		t.Fatal(err)
	}
	var tx struct{ Shop map[string]any }
	if err := json.Unmarshal(b, &tx); err != nil {
		t.Fatal(err)
	}
	js, err := webFS.ReadFile("web/vault-filter.js")
	if err != nil {
		t.Fatal(err)
	}
	for k := range tx.Shop {
		if strings.HasPrefix(k, "filterAlways") || strings.HasPrefix(k, "filterNever") {
			t.Errorf("text %s belongs to the removed name lists", k)
		}
	}
	for _, k := range []string{"filterBases", "filterBasesNote", "filterMigrated", "baseSearch", "baseDefault", "baseKeep", "baseSkip", "baseMixed",
		"baseAll", "baseBulkLabel", "baseLeafLabel", "baseNone", "baseGem", "baseGemNote"} {
		if _, ok := tx.Shop[k]; !ok {
			t.Errorf("vault.json shop.%s is missing", k)
		}
		if !strings.Contains(string(js), "ST."+k) {
			t.Errorf("vault-filter.js never reads ST.%s", k)
		}
	}
}
