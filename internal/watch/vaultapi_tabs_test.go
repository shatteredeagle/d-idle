package watch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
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

// tabsRig: knob on, three armors placed in main (0,0) and (2,0) and t1 (0,0), three identical gems stacked in t1 (2,0),
// one armor on the shelf (recorded without a position, as an old record is).
type tabsRig struct {
	s      *vault.Store
	a      *VaultAPI
	on     *bool
	armor  []string
	gems   []string
	shelfA string
}

func newTabsRig(t *testing.T) *tabsRig {
	t.Helper()
	on := true
	s := tabsVault(t, &on)
	r := &tabsRig{s: s, on: &on}
	for i, at := range []vault.At{{Tab: "main", X: 0, Y: 0, W: 2, H: 3}, {Tab: "main", X: 2, Y: 0, W: 2, H: 3}, {Tab: "t1", X: 0, Y: 0, W: 2, H: 3}} {
		at := at
		rec, err := s.AddAt(tabArmor(i), &at, 0)
		if err != nil {
			t.Fatal(err)
		}
		r.armor = append(r.armor, rec.ID)
	}
	for i := 0; i < 3; i++ {
		rec, err := s.AddAt(tabGem(), &vault.At{Tab: "t1", X: 2, Y: 0, W: 1, H: 1}, 0)
		if err != nil {
			t.Fatalf("gem %d: %v", i, err)
		}
		r.gems = append(r.gems, rec.ID)
	}
	rec, err := s.Add(tabArmor(9))
	if err != nil {
		t.Fatal(err)
	}
	r.shelfA = rec.ID
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	tiers, _ := vault.DefaultTiers()
	r.a = NewVaultAPI()
	r.a.Bind(VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Tiers: tiers, Footprint: tabSizes, Placer: vaultplace.New(cfg)})
	return r
}

func (r *tabsRig) post(t *testing.T, route string, body any) (int, VaultTabsReply) {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", route, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.a.PostHandler(AnswerOptions{}, route).ServeHTTP(w, req)
	var rep VaultTabsReply
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		t.Fatalf("%s: %v %s", route, err, w.Body)
	}
	return w.Code, rep
}

func (r *tabsRig) at(t *testing.T, id string) *vault.At {
	t.Helper()
	rec, ok := r.s.Get(id)
	if !ok {
		t.Fatalf("no record %s", id)
	}
	return rec.At
}

type mv = map[string]any

// move is one move of a batch; without x and y it asks for the first free place in the tab.
func move(id, tab string, xy ...int) mv {
	at := mv{"tab": tab}
	if len(xy) == 2 {
		at["x"], at["y"] = xy[0], xy[1]
	}
	return mv{"id": id, "at": at}
}

func TestVaultTabsViewOn(t *testing.T) {
	r := newTabsRig(t)
	code, v := getVault(t, r.a, "/api/vault")
	if code != 200 || v.Tabs == nil {
		t.Fatalf("%d tabs %+v", code, v.Tabs)
	}
	tv := v.Tabs
	if tv.Version != r.s.Version() || tv.Shelf != 1 || len(tv.Tabs) != 2 || tv.Tabs[0].ID != "main" || tv.Tabs[1].ID != "t1" {
		t.Fatalf("tabs view %+v", tv)
	}
	main, t1 := tv.Tabs[0], tv.Tabs[1]
	if !main.Grid || main.Cols != 4 || main.Rows != 3 || main.Cells != 12 || main.Used != 12 || len(main.Places) != 2 {
		t.Fatalf("main %+v", main)
	}
	if t1.Used != 7 || len(t1.Places) != 2 || len(t1.Places[1].IDs) != 3 || t1.Places[1].Code != "tgm" || t1.Places[1].At.X != 2 {
		t.Fatalf("t1 (a stack of three gems) %+v", t1)
	}
	byID := map[string]VaultItem{}
	for _, it := range v.Items {
		byID[it.ID] = it
	}
	if it := byID[r.armor[1]]; it.At == nil || it.At.Tab != "main" || it.At.X != 2 || it.W != 2 || it.H != 3 {
		t.Fatalf("placed row %+v", it)
	}
	if it := byID[r.shelfA]; it.At != nil || it.W != 2 || it.H != 3 {
		t.Fatalf("shelf row (footprint from the table, no position) %+v", it)
	}
	if _, sv := getVault(t, r.a, "/api/vault?tab=shelf"); sv.Total != 1 || sv.Items[0].ID != r.shelfA {
		t.Fatalf("?tab=shelf: %+v", sv.Items)
	}
	if _, tv := getVault(t, r.a, "/api/vault?tab=t1"); tv.Total != 4 {
		t.Fatalf("?tab=t1: total %d", tv.Total)
	}
	// No hint drawn from the vault's contents beyond what lies where (design 8): no usability, no filter counts.
	body := strings.ToLower(string(rawGet(t, r.a, "/api/vault")))
	for _, w := range []string{"usable", "filter", "would"} {
		if strings.Contains(body, w) {
			t.Fatalf("the reply carries %q", w)
		}
	}
}

// One batch is all or none: a refused second move leaves the first undone and the version unchanged.
func TestVaultTabsMoveBatchAtomic(t *testing.T) {
	r := newTabsRig(t)
	ver := r.s.Version()
	code, rep := r.post(t, VaultMoveRoute, mv{"ver": ver, "moves": []mv{move(r.gems[2], "t1", 3, 0), move(r.armor[0], "main", 2, 0)}})
	if code != 409 || rep.OK || rep.Code != VaultCodeOverlap {
		t.Fatalf("%d %+v", code, rep)
	}
	if g, a := r.at(t, r.gems[2]), r.at(t, r.armor[0]); g.X != 2 || a.X != 0 || r.s.Version() != ver || rep.Version != ver {
		t.Fatalf("a refused batch changed something: gem %+v armor %+v ver %d -> %d", g, a, ver, r.s.Version())
	}
	// A swap of the two main armors is one valid batch (everything leaves before anything lands).
	code, rep = r.post(t, VaultMoveRoute, mv{"ver": ver, "moves": []mv{move(r.armor[0], "main", 2, 0), move(r.armor[1], "main", 0, 0)}})
	if code != 200 || !rep.OK || len(rep.Moved) != 2 || rep.Version == ver {
		t.Fatalf("swap: %d %+v", code, rep)
	}
	if a, b := r.at(t, r.armor[0]), r.at(t, r.armor[1]); a.X != 2 || b.X != 0 {
		t.Fatalf("swap landed %+v %+v", a, b)
	}
}

func TestVaultTabsMoveRefusals(t *testing.T) {
	r := newTabsRig(t)
	ver := r.s.Version()
	for _, c := range []struct {
		name string
		body mv
		code string
	}{
		{"stale", mv{"ver": ver - 1, "moves": []mv{move(r.armor[2], "t1", 0, 0)}}, VaultCodeStale},
		{"no ver", mv{"moves": []mv{move(r.armor[2], "t1", 0, 0)}}, "ver"},
		{"overlap", mv{"ver": ver, "moves": []mv{move(r.shelfA, "main", 1, 0)}}, VaultCodeOverlap},
		{"outside", mv{"ver": ver, "moves": []mv{move(r.shelfA, "t1", 3, 0)}}, VaultCodeOutside},
		{"unknown tab", mv{"ver": ver, "moves": []mv{move(r.shelfA, "t9", 0, 0)}}, VaultCodeUnknownTab},
		{"tab full", mv{"ver": ver, "moves": []mv{move(r.shelfA, "main")}}, VaultCodeTabFull},
		{"onto the shelf", mv{"ver": ver, "moves": []mv{move(r.armor[0], vault.ShelfTab, 0, 0)}}, VaultCodeShelf},
		{"onto a stack of another item", mv{"ver": ver, "moves": []mv{move(r.armor[2], "t1", 2, 0)}}, VaultCodeOverlap},
		{"missing", mv{"ver": ver, "moves": []mv{move("v-none", "t1", 0, 0)}}, "missing"},
	} {
		code, rep := r.post(t, VaultMoveRoute, c.body)
		if code < 400 || rep.OK || rep.Code != c.code {
			t.Errorf("%s: %d %+v", c.name, code, rep)
		}
	}
	if r.s.Version() != ver {
		t.Fatal("a refusal changed the vault")
	}
	*r.on = false
	if code, rep := r.post(t, VaultMoveRoute, mv{"ver": ver, "moves": []mv{move(r.armor[2], "t1", 0, 0)}}); code != 409 || rep.Code != VaultCodeTabsOff {
		t.Fatalf("knob off: %d %+v", code, rep)
	}
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "order": []string{"t1", "main"}}); code != 409 || rep.Code != VaultCodeTabsOff {
		t.Fatalf("knob off, tabs route: %d %+v", code, rep)
	}
}

// The shelf gives and never takes: an old record moves out into a tab (first fit) and cannot go back; a stack splits
// and joins.
func TestVaultTabsShelfMovesOutOnly(t *testing.T) {
	r := newTabsRig(t)
	code, rep := r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.shelfA, "t1")}})
	if code != 409 || rep.Code != VaultCodeTabFull {
		t.Fatalf("t1 has no 2 by 3 hole: %d %+v", code, rep)
	}
	code, rep = r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.gems[2], "t1", 3, 0)}})
	if code != 200 || r.at(t, r.gems[2]).X != 3 {
		t.Fatalf("split a stack: %d %+v", code, rep)
	}
	code, rep = r.post(t, VaultMoveRoute, mv{"ver": rep.Version, "moves": []mv{move(r.gems[2], "t1", 2, 0)}})
	if code != 200 || r.at(t, r.gems[2]).X != 2 {
		t.Fatalf("join a stack: %d %+v", code, rep)
	}
	if code, _ := r.post(t, VaultMoveRoute, mv{"ver": rep.Version, "moves": []mv{move(r.armor[2], vault.ShelfTab), move(r.shelfA, "t1", 0, 0)}}); code != 409 {
		t.Fatal("a batch with a move onto the shelf was taken")
	}
	if err := r.s.SetTab(vault.Tab{ID: "t2", Kind: vault.KindPlain, Cols: 4, Rows: 3}, "test"); err != nil { // the shop's part (card tabshop)
		t.Fatal(err)
	}
	code, rep = r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.shelfA, "t2")}})
	if code != 200 || len(rep.Moved) != 1 || rep.Moved[0].At.Tab != "t2" || rep.Moved[0].At.X != 0 || rep.Moved[0].At.W != 2 || rep.Moved[0].At.H != 3 {
		t.Fatalf("shelf to t2 (first fit): %d %+v", code, rep)
	}
	if n := len(r.s.Unplaced()); n != 0 {
		t.Fatalf("shelf still holds %d", n)
	}
	if code, rep := r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.shelfA, vault.ShelfTab)}}); code != 409 || rep.Code != VaultCodeShelf {
		t.Fatalf("back onto the shelf: %d %+v", code, rep)
	}
}

func TestVaultTabsOrderAndRename(t *testing.T) {
	r := newTabsRig(t)
	ver := r.s.Version()
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "order": []string{"t1", "main"}}); code != 200 || !rep.OK {
		t.Fatalf("order: %d %+v", code, rep)
	}
	if tabs := r.s.Tabs(); tabs[0].ID != "t1" {
		t.Fatalf("order not applied: %+v", tabs)
	}
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "order": []string{"main", "t1"}}); code != 409 || rep.Code != VaultCodeStale {
		t.Fatalf("stale order: %d %+v", code, rep)
	}
	ver = r.s.Version()
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "order": []string{"main", "t7"}}); code != 409 || rep.Code != VaultCodeUnknownTab {
		t.Fatalf("unknown tab in order: %d %+v", code, rep)
	}
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "order": []string{"main"}}); code != 400 || rep.Code != "order" {
		t.Fatalf("short order: %d %+v", code, rep)
	}
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": ver, "rename": mv{"id": "t1", "name": "Rares"}}); code != 200 || !rep.OK {
		t.Fatalf("rename: %d %+v", code, rep)
	}
	if _, v := getVault(t, r.a, "/api/vault"); v.Tabs.Tabs[0].Name != "Rares" {
		t.Fatalf("renamed tab %+v", v.Tabs.Tabs[0])
	}
	if code, rep := r.post(t, VaultTabsRoute, mv{"ver": r.s.Version(), "rename": mv{"id": "t1", "name": strings.Repeat("x", 41)}}); code != 400 || rep.Code != "name" {
		t.Fatalf("long name: %d %+v", code, rep)
	}
}

// A currency tab takes only its kind, in the item's slot.
func TestVaultTabsCurrencyMove(t *testing.T) {
	r := newTabsRig(t)
	if err := r.s.SetTab(vault.Tab{ID: "gems", Kind: "gems", Name: "Gems"}, "test"); err != nil {
		t.Fatal(err)
	}
	code, rep := r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.gems[0], "gems"), move(r.gems[1], "gems")}})
	if code != 200 || len(rep.Moved) != 2 || rep.Moved[0].At.Slot != "tgm" || rep.Moved[1].At.Slot != "tgm" {
		t.Fatalf("gems into the gem tab: %d %+v", code, rep)
	}
	if code, rep := r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.armor[0], "gems")}}); code != 409 || rep.Code != VaultCodeSlot {
		t.Fatalf("armor into the gem tab: %d %+v", code, rep)
	}
}
