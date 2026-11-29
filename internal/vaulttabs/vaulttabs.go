// Package vaulttabs joins the vault store (internal/vault, card tabstore) to the pure placer (internal/vaultplace, card
// tabplace) for the player's side (card tabapi, docs/design/vault-tabs-2026-11-28.md sections 5.2 and 5.4): the items
// that enter by the player's own action (the piece that comes off on Equip, a taken-back item) and the vault page's
// "send to that tab" move. The recorder's drop chain is card tabwire's and does not live here.
//
// Item sizes are the game's item table read at runtime (vault.DataFootprint); nothing of it is in the repo.
package vaulttabs

import (
	"encoding/json"
	"errors"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// Sizer is the game's footprint of a base code (vault.DataFootprint over *data.DB); ok false when unknown.
type Sizer func(code string) (w, h int, ok bool)

// Input is the placer's view of the store: the version (read FIRST, so a change after it makes a commit stale rather
// than letting a plan made on newer contents pass), the tabs in the player's order and what each holds.
func Input(st *vault.Store) (uint64, []vaultplace.Tab, vaultplace.Layout) {
	ver := st.Version()
	vt := st.Tabs()
	tabs := make([]vaultplace.Tab, 0, len(vt))
	lay := vaultplace.Layout{}
	for _, t := range vt {
		tabs = append(tabs, Tab(t))
		o, err := st.Occupancy(t.ID)
		if err != nil {
			continue
		}
		for _, u := range o.Items {
			var types []string
			if r, ok := st.Get(u.ID); ok {
				types = r.Chain
			}
			lay[t.ID] = append(lay[t.ID], vaultplace.Unit{ID: u.ID, At: PlaceAt(u.At), Hash: u.Hash, Code: u.Code, Types: types})
		}
	}
	return ver, tabs, lay
}

// Tab converts a store tab. An affinity that does not decode claims nothing (an empty affinity, so the tab is not
// mistaken for a plain overflow tab either).
func Tab(t vault.Tab) vaultplace.Tab {
	pt := vaultplace.Tab{ID: t.ID, Kind: t.Kind, Name: t.Name, Cols: t.Cols, Rows: t.Rows, AffTier: vaultplace.Tier(t.AffTier), CapTier: t.CapTier}
	if len(t.Aff) > 0 && string(t.Aff) != "null" {
		var a vaultplace.Affinity
		if json.Unmarshal(t.Aff, &a) != nil {
			a = vaultplace.Affinity{}
		}
		pt.Aff = &a
	}
	return pt
}

// PlaceAt and StoreAt convert a position between the two packages (the same `at` object of the log).
func PlaceAt(a vault.At) vaultplace.At {
	return vaultplace.At{Tab: a.Tab, X: a.X, Y: a.Y, W: a.W, H: a.H, Slot: a.Slot}
}

func StoreAt(a vaultplace.At) vault.At {
	return vault.At{Tab: a.Tab, X: a.X, Y: a.Y, W: a.W, H: a.H, Slot: a.Slot}
}

// Item is what the placer knows of a vault item: base code, type chain, label, quality and content hash. No affix or
// usability field (design 8).
func Item(it vault.Item) vaultplace.Item {
	return vaultplace.Item{Code: it.Code, Types: it.Chain, Name: it.Name, Quality: it.Quality, Hash: vault.ContentHash(it.Raw)}
}

// Where an AddPlayer item went.
const (
	WhereShelf = "shelf" // recorded without a position (no room anywhere, no table, or tabs off)
)

// AddPlayer records an item that enters by the player's own action through the PLAYER chain (design 5.2): claimers in
// the player's tab order, the main tab, the plain tabs, any grid tab with room, then the shelf. It is never filtered and
// never refused for want of room. With tabs off, without a placer or a size for the item, it is exactly Store.Add.
// where is the placed tab id, WhereShelf, or "" with tabs off. A plan that went stale before the commit is planned
// once more; a second miss goes to the shelf.
func AddPlayer(p *vaultplace.Placer, size Sizer, st *vault.Store, it vault.Item) (rec *vault.Rec, where string, err error) {
	if p == nil || size == nil || !st.TabsOn() {
		rec, err = st.Add(it)
		return rec, "", err
	}
	if w, h, ok := size(it.Code); ok {
		for try := 0; try < 2; try++ {
			ver, tabs, lay := Input(st)
			d := p.PlanPlayer(Item(it), vaultplace.Footprint{W: w, H: h}, tabs, lay)
			if d.Outcome != vaultplace.Place {
				break
			}
			at := StoreAt(d.At)
			rec, err = st.AddAt(it, &at, ver)
			if err == nil {
				return rec, at.Tab, nil
			}
			if !errors.Is(err, vault.ErrStale) {
				break
			}
		}
	}
	rec, err = st.Add(it)
	return rec, WhereShelf, err
}

// Fit is the first place in one tab for a record (the page's drop onto a tab label, design 5.4): a stack of the same
// content with room, else the first free rectangle in reading order; on a currency tab its slot under the cap. lay must
// not hold the record itself. ok false: the tab has no room for it (or does not accept it).
func Fit(p *vaultplace.Placer, tab vaultplace.Tab, lay vaultplace.Layout, it vaultplace.Item, fp vaultplace.Footprint) (vault.At, bool) {
	d := p.PlanPlayer(it, fp, []vaultplace.Tab{tab}, lay)
	if d.Outcome != vaultplace.Place || d.At.Tab != tab.ID {
		return vault.At{}, false
	}
	return StoreAt(d.At), true
}
