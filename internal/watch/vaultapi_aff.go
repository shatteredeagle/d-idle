package watch

import (
	"encoding/json"
	"net/http"
	"strconv"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
)

// The affinity editor and the currency tab view on the page's API (card shopui, docs/design/vault-tabs-2026-11-28.md
// sections 9 and 12). POST /api/vault/tabs {ver, affinity:{id, aff}} sets a plain tab's affinity within the tier it owns
// (changing it inside that tier is free, design 9.1; a bigger shape needs the next tier from the shop); aff null clears
// it. GET /api/vault's tabs block carries the grid the editor draws (rows and rarity columns from data/vault/tabs.json)
// and, on a currency tab, its per-type cap and each slot's cap key, so the page shows "23 of 30" without knowing which
// grade belongs to which gem type. Nothing here reads the loot filter.

// VaultCodeAffTier refuses an affinity whose shape needs a tier the tab does not own; VaultCodeAffKind one on a tab that
// takes none (the main tab, a currency tab); VaultCodeAff an affinity with unknown rows or rarity words.
const (
	VaultCodeAffTier = "aff_tier"
	VaultCodeAffKind = "aff_kind"
	VaultCodeAff     = "aff"
)

// VaultAffGrid is the editor's grid: the rows (NoRarity rows take one tick), the row of everything else and the rarity
// columns, all in table order.
type VaultAffGrid struct {
	Rows     []vaultplace.Row `json:"rows"`
	Other    string           `json:"other"`
	Rarities []string         `json:"rarities"`
}

type vaultTabAffinity struct {
	ID  string               `json:"id"`
	Aff *vaultplace.Affinity `json:"aff"`
}

// affGrid is the editor's grid from the placer's table (nil without a placer).
func (d *VaultDesk) affGrid() *VaultAffGrid {
	if d.Placer == nil || d.Placer.Config() == nil {
		return nil
	}
	c := d.Placer.Config()
	return &VaultAffGrid{Rows: c.Rows, Other: c.OtherRow,
		Rarities: []string{vaultplace.Plain, vaultplace.Magic, vaultplace.Rare, vaultplace.Set, vaultplace.Unique}}
}

// currencyView fills the cap and the cap keys of the currency tabs in v (needs the placer; a grid tab is left alone).
func (d *VaultDesk) currencyView(st *vault.Store, v *VaultTabsView) {
	if d.Placer == nil {
		return
	}
	var types map[string][]string
	for i := range v.Tabs {
		t := &v.Tabs[i]
		if t.Grid {
			continue
		}
		if types == nil {
			types = map[string][]string{}
			_, _, lay := vaulttabs.Input(st)
			for _, us := range lay {
				for _, u := range us {
					types[u.ID] = u.Types
				}
			}
		}
		t.Cap = d.Placer.Cap(vaultplace.Tab{ID: t.ID, Kind: t.Kind, CapTier: t.CapTier})
		for k := range t.Places {
			p := &t.Places[k]
			if len(p.IDs) > 0 {
				p.Key = d.Placer.CapKey(t.Kind, p.Code, types[p.IDs[0]])
			}
		}
	}
}

// setAffinity is the affinity change of POST /api/vault/tabs.
func (d *VaultDesk) setAffinity(st *vault.Store, t vault.Tab, a *vaultplace.Affinity) error {
	if t.Kind != vault.KindPlain {
		return refuse(http.StatusConflict, VaultCodeAffKind, "", "only a bought plain tab takes an affinity")
	}
	if d.Placer == nil {
		return refuse(http.StatusServiceUnavailable, VaultCodeAff, "", "this bot has no tab table: the affinity cannot be checked")
	}
	if a == nil || d.Placer.NeedTier(a) == vaultplace.TierNone {
		t.Aff = nil
		return st.SetTab(t, "player affinity")
	}
	if err := d.Placer.CheckAffinity(a, vaultplace.TierTypeRare); err != nil { // the words first, the tier below
		return refuse(http.StatusBadRequest, VaultCodeAff, "", err.Error())
	}
	if need, own := d.Placer.NeedTier(a), vaultplace.Tier(t.AffTier); need > own {
		return refuse(http.StatusConflict, VaultCodeAffTier, "", "this affinity needs tier "+strconv.Itoa(int(need))+"; the tab owns tier "+strconv.Itoa(int(own)))
	}
	b, err := json.Marshal(a)
	if err != nil {
		return refuse(http.StatusBadRequest, VaultCodeAff, "", err.Error())
	}
	t.Aff = b
	return st.SetTab(t, "player affinity")
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// VaultShopScript is the page module of the shop, the affinity editor, the currency slots and the filter panel
// (web/vault-shop.js); mounted with the Vault page.
const VaultShopScript = "/watch/vault-shop.js"

// VaultShopAsset serves VaultShopScript.
func VaultShopAsset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/vault-shop.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		serveAsset(w, r, "vault-shop.js", b, func(w http.ResponseWriter) { pactHdr(w, "text/javascript; charset=utf-8") })
	})
}
