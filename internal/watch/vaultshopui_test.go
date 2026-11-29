package watch

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/vaultplace"
)

// Card shopui: the page helpers of vault-shop.js in node (skipped without it), the affinity tier compared with the placer's
// NeedTier on the real data/vault/tabs.json grid.
func TestVaultShopUIJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	cfg, err := vaultplace.Parse(vaultdata.Tabs)
	if err != nil {
		t.Fatal(err)
	}
	p := vaultplace.New(cfg)
	grid := (&VaultDesk{Placer: p}).affGrid()
	rarCol := map[string][]string{}
	whole := map[string][]string{}
	for _, r := range cfg.Rows {
		if !r.NoRarity {
			rarCol[r.ID] = []string{vaultplace.Rare, vaultplace.Unique}
		}
	}
	whole["gloves"] = grid.Rarities
	whole["boots"] = grid.Rarities
	affs := map[string]*vaultplace.Affinity{
		"empty":          {V: 1, Cells: map[string][]string{}},
		"rare-unique":    {V: 1, Cells: rarCol},
		"whole-rows":     {V: 1, Cells: whole},
		"rare-gloves":    {V: 1, Cells: map[string][]string{"gloves": {vaultplace.Rare}}},
		"gems-only":      {V: 1, Cells: map[string][]string{"gems": {vaultplace.Plain}}},
		"other-only":     {V: 1, Cells: map[string][]string{grid.Other: {vaultplace.Plain}}},
		"col-plus-runes": {V: 1, Cells: mergeCells(rarCol, map[string][]string{"runes": {vaultplace.Plain}})},
	}
	type tc struct {
		Name string               `json:"name"`
		Aff  *vaultplace.Affinity `json:"aff"`
		Want int                  `json:"want"`
	}
	var cases []tc
	for n, a := range affs {
		cases = append(cases, tc{n, a, int(p.NeedTier(a))})
	}
	dir := t.TempDir()
	cj, _ := json.Marshal(map[string]any{"grid": grid, "cases": cases})
	files := map[string][]byte{"cases.json": cj}
	for n, name := range map[string]string{"vault-shop.js": "vault-shop.mjs", "vault-logic.js": "vault-logic.mjs", "vault.json": "vault.json"} {
		b, err := webFS.ReadFile("web/" + n)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = []byte(strings.Replace(string(b), "'/watch/vault-logic.js'", "'./vault-logic.mjs'", 1))
	}
	hb, err := os.ReadFile("testdata/vault_shop.mjs")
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
	i := strings.LastIndex(string(out), "{\"fails\"")
	if i < 0 {
		t.Fatalf("no result line\n%s", out)
	}
	var res struct {
		Fails []string `json:"fails"`
	}
	if err := json.Unmarshal(out[i:], &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, f := range res.Fails {
		t.Error(f)
	}
}

func mergeCells(a, b map[string][]string) map[string][]string {
	out := map[string][]string{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

// Every typed refusal of the shop and of the affinity route has a plain sentence on the page; the page loads the module,
// and the module is served.
func TestVaultShopUITexts(t *testing.T) {
	b, err := webFS.ReadFile("web/vault.json")
	if err != nil {
		t.Fatal(err)
	}
	var texts struct {
		Shop struct {
			Refusals map[string]string `json:"refusals"`
			Help     map[string]string `json:"help"`
		} `json:"shop"`
	}
	if err := json.Unmarshal(b, &texts); err != nil {
		t.Fatal(err)
	}
	for _, e := range []*vaultkeep.ShopError{vaultkeep.ErrShopOff, vaultkeep.ErrShopLocked, vaultkeep.ErrShopMeasured, vaultkeep.ErrShopNoPay,
		vaultkeep.ErrShopPayOff, vaultkeep.ErrShopBroke, vaultkeep.ErrShopReserve, vaultkeep.ErrShopUnknownTab, vaultkeep.ErrShopUnknown,
		vaultkeep.ErrShopKind, vaultkeep.ErrShopMaxTier, vaultkeep.ErrShopOwned, vaultkeep.ErrShopConfirm, vaultkeep.ErrShopPrice,
		vaultkeep.ErrShopBusy, vaultkeep.ErrShopKey, vaultkeep.ErrShopPending, vaultkeep.ErrShopPay} {
		if texts.Shop.Refusals[e.Code] == "" {
			t.Errorf("no page text for the shop refusal %s", e.Code)
		}
	}
	for _, c := range []string{VaultCodeAffTier, VaultCodeAffKind, VaultCodeAff} {
		if texts.Shop.Refusals[c] == "" {
			t.Errorf("no page text for the affinity refusal %s", c)
		}
	}
	for _, id := range []string{"vaultshop", "vaultaffinity", "lootfilter"} {
		if texts.Shop.Help[id] == "" {
			t.Errorf("no [?] text for %s", id)
		}
	}
	html, _ := webFS.ReadFile("web/vault.html")
	if !strings.Contains(string(html), `src="`+VaultShopScript+`"`) {
		t.Error("vault.html does not load the shop module")
	}
	w := httptest.NewRecorder()
	VaultShopAsset().ServeHTTP(w, httptest.NewRequest("GET", VaultShopScript, nil))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "javascript") || !strings.Contains(w.Body.String(), "export function mountShop") {
		t.Errorf("asset: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
}
