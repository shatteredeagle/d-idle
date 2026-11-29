package vault_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// The fixed interface between the store and the placer (design 14, cards tabstore and tabplace): the store's tabs and
// occupancy convert to the placer's types through their JSON, and every position the placer plans is one the store
// accepts, until the placer answers nowhere. Two heroes, as the other vault tests.
func TestPlacerDecisionsAreAcceptedByTheStore(t *testing.T) {
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	p := vaultplace.New(cfg)
	for _, hero := range []string{"sorceress", "paladin"} {
		s, err := vault.Open(t.TempDir(), hero, vault.Options{NoSync: true, Tabs: func() bool { return true }})
		if err != nil {
			t.Fatal(err)
		}
		placed, stacked := 0, 0
		for i := 0; ; i++ {
			it := vault.Item{Raw: fmt.Sprintf("%08x", i), Code: "wsp", Name: "War Scepter", Quality: 4, Ilvl: 10, Chain: []string{"scep", "weap"}}
			fp := vaultplace.Footprint{W: 2, H: 3}
			if i%3 == 0 { // gems: identical bytes, so they stack
				it = vault.Item{Raw: "67656d", Code: "gcb", Name: "Chipped Sapphire", Chain: []string{"gems", "gem"}}
				fp = vaultplace.Footprint{W: 1, H: 1}
			}
			var tabs []vaultplace.Tab
			b, _ := json.Marshal(s.Tabs())
			if err := json.Unmarshal(b, &tabs); err != nil {
				t.Fatalf("tabs do not convert: %v", err)
			}
			lay := vaultplace.Layout{}
			for _, tb := range s.Tabs() {
				o, err := s.Occupancy(tb.ID)
				if err != nil {
					t.Fatal(err)
				}
				for _, u := range o.Items {
					var at vaultplace.At
					b, _ := json.Marshal(u.At)
					json.Unmarshal(b, &at)
					r, _ := s.Get(u.ID)
					lay[tb.ID] = append(lay[tb.ID], vaultplace.Unit{ID: u.ID, At: at, Hash: u.Hash, Code: u.Code, Types: r.Chain})
				}
			}
			d := p.Plan(vaultplace.Item{Code: it.Code, Types: it.Chain, Name: it.Name, Quality: it.Quality, Hash: vault.ContentHash(it.Raw)}, fp, tabs, lay, nil)
			if d.Outcome == vaultplace.Nowhere {
				break
			}
			if d.Outcome != vaultplace.Place {
				t.Fatalf("%s: drop %d: %v %s", hero, i, d.Outcome, d.Why)
			}
			var at vault.At
			b, _ = json.Marshal(d.At)
			json.Unmarshal(b, &at)
			if _, err := s.AddAt(it, &at, s.Version()); err != nil {
				t.Fatalf("%s: drop %d: the store refused the placer's %s (%s): %v", hero, i, at, d.Why, err)
			}
			placed++
			if d.Stack {
				stacked++
			}
			if i > 2000 {
				t.Fatalf("%s: the placer never answered nowhere", hero)
			}
		}
		if placed < 40 || stacked == 0 {
			t.Fatalf("%s: placed %d, stacked %d", hero, placed, stacked)
		}
		s.Close()
	}
}
