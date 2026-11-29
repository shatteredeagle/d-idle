package watch

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
)

// tabsVault opens a vault whose loot.vaultTabs reads *on, with the two small starter grids (main 4 by 3, t1 4 by 3) and
// a fake footprint table (test data, never the game's).
func tabsVault(t testing.TB, on *bool) *vault.Store {
	t.Helper()
	s, err := vault.OpenHero(t.TempDir(), "Sorc", vault.Options{Capacity: func() int { return 20 }, NoSync: true,
		Now:  func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) },
		Tabs: func() bool { return *on }, Footprint: tabSizes,
		StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 4, Rows: 3}, {ID: "t1", Kind: vault.KindPlain, Cols: 4, Rows: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// tabSizes is a fake item table: two kinds, a 2 by 3 armor and 1 by 1 gems.
func tabSizes(code string) (int, int, bool) {
	switch code {
	case "tar":
		return 2, 3, true
	case "tgm":
		return 1, 1, true
	}
	return 0, 0, false
}

func tabArmor(i int) vault.Item {
	return vault.Item{Hero: "Sorc", Raw: fmt.Sprintf("a0%06x", i), Code: "tar", Name: fmt.Sprintf("Test Armor %d", i), Quality: 6, Ilvl: 20 + i,
		Identified: true, Chain: []string{"tors", "armo"}, Found: vault.Found{Time: time.Date(2026, 11, 16, 0, 0, i, 0, time.UTC), Area: "Cold Plains"}, Value: 100 + i}
}

func tabGem() vault.Item {
	return vault.Item{Hero: "Sorc", Raw: "67656d", Code: "tgm", Name: "Chipped Test Gem", Quality: 2, Ilvl: 5, Identified: true,
		Chain: []string{"gems", "gem"}, Found: vault.Found{Time: time.Date(2026, 11, 16, 0, 1, 0, 0, time.UTC)}, Value: 7}
}

func rawGet(t testing.TB, a *VaultAPI, path string) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != 200 {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

const tabsOffGolden = "testdata/vault_tabs_off.golden.json"

// With loot.vaultTabs 0 the reply of GET /api/vault is exactly today's, also for a log written with tabs on (positions,
// tab and move lines): the golden was written by the API before card tabapi.
func TestVaultTabsKnobOffIsTodaysReply(t *testing.T) {
	plain := false
	s := tabsVault(t, &plain)
	for i := 0; i < 3; i++ {
		if _, err := s.Add(tabArmor(i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Add(tabGem()); err != nil {
		t.Fatal(err)
	}
	got := rawGet(t, vaultAPI(s, true), "/api/vault?facets=1")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if _, err := os.Stat(tabsOffGolden); err != nil {
			if err := os.WriteFile(tabsOffGolden, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	want, err := os.ReadFile(tabsOffGolden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("knob off differs from the golden:\n got %s\nwant %s", got, want)
	}

	// The same records written with tabs on (placed, moved), read with the knob back at 0.
	on := true
	s2 := tabsVault(t, &on)
	for i := 0; i < 3; i++ {
		it := tabArmor(i)
		at := vault.At{Tab: vault.MainTab, X: 2 * (i % 2), Y: 0, W: 2, H: 3}
		if i == 2 {
			at.Tab, at.X = "t1", 0
		}
		if _, err := s2.AddAt(it, &at, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s2.Add(tabGem()); err != nil {
		t.Fatal(err)
	}
	on = false
	if got2 := rawGet(t, vaultAPI(s2, true), "/api/vault?facets=1&tab=main"); !bytes.Equal(got2, want) {
		t.Fatalf("a tabs log read with the knob off differs from the golden:\n got %s\nwant %s", got2, want)
	}
}
