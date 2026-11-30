package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"d2lod-bot/internal/data"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/watch"
)

// artDB is a made-up item table (test data, never the game's): enough rows for the vault view to resolve name, icon and
// footprint from an item CODE alone, for a Paladin and a Sorceress set of records.
func artDB() *data.DB {
	return &data.DB{
		Items: []*data.ItemBase{
			{Code: "pa1", Display: "Test Shield", Width: 2, Height: 3, InvFile: "invTsh", UniqueInvFile: "invTshU", SetInvFile: "invTshS"},
			{Code: "hla", Display: "Test Cuirass", Width: 2, Height: 3, InvFile: "invTcu"},
			{Code: "wnd", Display: "Test Wand", Width: 1, Height: 2, InvFile: "invTwa"},
			{Code: "skc", Display: "Test Skull", Width: 2, Height: 2, InvFile: "invTsk"},
			{Code: "nof", Display: "No Icon Item", Width: 1, Height: 1},
		},
		Uniques:  []*data.UniqueItem{{Row: 0, Code: "pa1", InvFile: "invTshX"}},
		SetItems: []*data.SetItem{{Row: 0, Code: "pa1"}},
	}
}

// artSizer is data.DB's ItemByCode over the made-up table (the real index is built by data.Open, not by a literal DB).
type artSizer struct{ db *data.DB }

func (a artSizer) ItemByCode(code string) *data.ItemBase {
	for _, b := range a.db.Items {
		if b.Code == code {
			return b
		}
	}
	return nil
}

// TestVaultViewResolvesFromCode: records that carry only the base code (the shape a recorded drop has when no name was stored)
// still come out of GET /api/vault with a name, an icon, a footprint and the tint, and the tab places carry them too, so a
// place the filter dims draws the picture and never the 3-letter code.
func TestVaultViewResolvesFromCode(t *testing.T) {
	db := artDB()
	now := func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }
	type rec struct {
		hero, raw, code string
		q, fidx         int
		eth             bool
		tint            string
		name, art       string
		w, h            int
	}
	for _, tc := range []struct {
		hero string
		rows []rec
	}{
		{"Pala", []rec{
			{raw: "a1", code: "pa1", q: 2, name: "Test Shield", art: "invtsh", w: 2, h: 3},
			{raw: "a2", code: "pa1", q: 7, fidx: 0, name: "Test Shield", art: "invtshx", w: 2, h: 3},
			{raw: "a3", code: "pa1", q: 5, fidx: 9, name: "Test Shield", art: "invtshs", w: 2, h: 3},
			{raw: "a4", code: "hla", q: 4, eth: true, tint: "t1c2", name: "Test Cuirass", art: "invtcu", w: 2, h: 3},
		}},
		{"Sorc", []rec{
			{raw: "b1", code: "wnd", q: 3, name: "Test Wand", art: "invtwa", w: 1, h: 2},
			{raw: "b2", code: "skc", q: 1, eth: true, name: "Test Skull", art: "invtsk", w: 2, h: 2},
			{raw: "b3", code: "nof", q: 2, name: "No Icon Item", w: 1, h: 1}, // no icon in the tables: the name stays, no art
		}},
	} {
		on := true
		s, err := vault.OpenHero(t.TempDir(), tc.hero, vault.Options{Capacity: func() int { return 50 }, NoSync: true, Now: now, Tabs: func() bool { return on },
			Footprint:   vault.DataFootprint(artSizer{db}),
			StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 8, Rows: 12}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		byID := map[string]rec{}
		x := 0
		for _, r := range tc.rows {
			w, h, _ := vault.DataFootprint(artSizer{db})(r.code)
			at := &vault.At{Tab: vault.MainTab, X: x, Y: 0, W: w, H: h}
			x += 2
			it := vault.Item{Hero: tc.hero, Raw: r.raw, Code: r.code, Quality: r.q, Ilvl: 20, Eth: r.eth, Tint: r.tint, FileIndex: r.fidx} // no Name: a recorded drop
			got, err := s.AddAt(it, at, 0)
			if err != nil {
				t.Fatal(err)
			}
			byID[got.ID] = r
		}
		tiers, _ := vault.DefaultTiers()
		api := watch.NewVaultAPI()
		api.Bind(watch.VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Tiers: tiers, Tip: vaultTipFor(db), Footprint: vault.DataFootprint(artSizer{db})})
		w := httptest.NewRecorder()
		api.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?tab=main", nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", tc.hero, w.Code, w.Body)
		}
		var v struct {
			Items []watch.VaultItem `json:"items"`
			Tabs  struct {
				Tabs []struct {
					Places []watch.VaultPlace `json:"places"`
				} `json:"tabs"`
			} `json:"tabs"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		if len(v.Items) != len(tc.rows) {
			t.Fatalf("%s: %d items, want %d", tc.hero, len(v.Items), len(tc.rows))
		}
		for _, it := range v.Items {
			want := byID[it.ID]
			if it.Name != want.name || it.Name == it.Code || it.Art != want.art || it.W != want.w || it.H != want.h {
				t.Errorf("%s %s: name %q art %q %dx%d, want %q %q %dx%d", tc.hero, it.Code, it.Name, it.Art, it.W, it.H, want.name, want.art, want.w, want.h)
			}
			if want.art != "" && it.Tint != want.tint {
				t.Errorf("%s %s: tint %q, want %q", tc.hero, it.Code, it.Tint, want.tint)
			}
			if it.Ethereal != want.eth {
				t.Errorf("%s %s: ethereal %v", tc.hero, it.Code, it.Ethereal)
			}
		}
		for _, p := range v.Tabs.Tabs[0].Places {
			want := byID[p.IDs[0]]
			if p.Name != want.name || p.Art != want.art {
				t.Errorf("%s place %s: name %q art %q, want %q %q", tc.hero, p.Code, p.Name, p.Art, want.name, want.art)
			}
		}
	}
}
