package watch

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The vault page with tabs (card tabui): vault-logic.js helpers and vault.js in a stub DOM against a fake /api/vault, with and
// without the tabs block (node, skipped without it).
func TestVaultTabsUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	dir := t.TempDir()
	for n, name := range map[string]string{"vault.js": "vault.mjs", "toast.js": "toast.cjs", "vault-logic.js": "vault-logic.mjs", "vault.json": "vault.json"} {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			t.Fatal(err)
		}
		if n == "vault.js" {
			b = []byte(strings.Replace(string(b), "'/watch/vault-logic.js'", "'./vault-logic.mjs'", 1))
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	hb, err := os.ReadFile("testdata/vault_tabs.mjs")
	if err != nil {
		t.Fatal(err)
	}
	h := filepath.Join(dir, "h.mjs")
	if err := os.WriteFile(h, hb, 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := exec.Command(node, h).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, b)
	}
	i := strings.LastIndex(string(b), "{\"fails\"")
	if i < 0 {
		t.Fatalf("no result line\n%s", b)
	}
	var out struct {
		Fails []string `json:"fails"`
	}
	if err := json.Unmarshal(b[i:], &out); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	for _, f := range out.Fails {
		t.Error(f)
	}
}
