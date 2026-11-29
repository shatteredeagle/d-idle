package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// The tab states of the vault fixture answer with the tabs block and the layout their comment says.
func TestVaultTabsFixtures(t *testing.T) {
	h := vaultFixture()
	for _, c := range []struct {
		mode         string
		shelfAtLeast int
		shelfAtMost  int
	}{{"tabs", 1, 39}, {"tabs-shelf", 40, 40}, {"tabs-full", 0, 39}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?vault="+c.mode+"&limit=1", nil))
		var v struct {
			Tabs *struct {
				Version uint64 `json:"version"`
				Shelf   int    `json:"shelf"`
				Tabs    []struct {
					ID     string            `json:"id"`
					Used   int               `json:"used"`
					Places []json.RawMessage `json:"places"`
				} `json:"tabs"`
			} `json:"tabs"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.Tabs == nil {
			t.Fatalf("%s: no tabs block (%v): %.200s", c.mode, err, w.Body)
		}
		if len(v.Tabs.Tabs) != 4 || v.Tabs.Tabs[0].ID != "main" {
			t.Fatalf("%s: tabs %+v", c.mode, v.Tabs.Tabs)
		}
		if v.Tabs.Shelf < c.shelfAtLeast || v.Tabs.Shelf > c.shelfAtMost {
			t.Fatalf("%s: shelf %d want %d..%d", c.mode, v.Tabs.Shelf, c.shelfAtLeast, c.shelfAtMost)
		}
		placed := 0
		for _, tb := range v.Tabs.Tabs {
			placed += len(tb.Places)
		}
		if placed+v.Tabs.Shelf != 40 {
			t.Fatalf("%s: placed %d + shelf %d is not 40", c.mode, placed, v.Tabs.Shelf)
		}
		if c.mode == "tabs" && v.Tabs.Tabs[0].Used == 0 {
			t.Fatalf("%s: Main is empty", c.mode)
		}
	}
}
