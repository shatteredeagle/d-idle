package scenario_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/watch"
)

// The vault tabs scenarios (tools/provingground/scenarios/vaulttabs.json) run on a hidden lab slot (a row stays pending until a run was GREEN). What
// can be proven offline is proven here against the REAL code: every field path an assertion reads exists in the real
// replies, and the api script of vault.tabs-move runs against the real handler and store and passes its own assertions.

var tabsScenarioIDs = []string{"loot.copy-and-sell", "loot.filter-reveal", "loot.filter-reveal-andariel", "vault.tabs-place", "vault.tabs-nowhere", "vault.tabs-move",
	"vault.tabs-affinity", "vault.gemtab-cap", "vault.shop-buy", "vault.shop-reserve", "cube.gems-from-tab"}

func loadTabsScenarios(t *testing.T) map[string]scenario.Scenario {
	t.Helper()
	all, err := scenario.LoadDir("../../tools/provingground/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]scenario.Scenario{}
	for _, s := range all {
		for _, id := range tabsScenarioIDs {
			if s.ID == id {
				out[id] = s
			}
		}
	}
	for _, id := range tabsScenarioIDs {
		if _, ok := out[id]; !ok {
			t.Fatalf("scenario %s is missing from vaulttabs.json", id)
		}
	}
	return out
}

// tabsFootprint is a fake item table (test data, never the game's).
func tabsFootprint(code string) (int, int, bool) {
	switch code {
	case "cap":
		return 2, 2, true
	case "lea":
		return 2, 3, true
	case "gcb", "rin":
		return 1, 1, true
	}
	return 0, 0, false
}

type tabsRig struct {
	st  *vault.Store
	api *watch.VaultAPI
	dir string
}

func newTabsRig(t *testing.T) *tabsRig {
	t.Helper()
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	var starters []vault.Tab
	for _, x := range cfg.StartTabs() {
		starters = append(starters, vault.Tab{ID: x.ID, Kind: x.Kind, Name: x.Name, Cols: x.Cols, Rows: x.Rows})
	}
	dir := t.TempDir()
	st, err := vault.OpenHero(dir, "Hero", vault.Options{Capacity: func() int { return 400 }, NoSync: true,
		Tabs: func() bool { return true }, Footprint: tabsFootprint, StarterTabs: starters,
		Now: func() time.Time { return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	tiers, err := vault.DefaultTiers()
	if err != nil {
		t.Fatal(err)
	}
	a := watch.NewVaultAPI()
	a.Bind(watch.VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return st }, Tiers: tiers, Footprint: tabsFootprint, Placer: vaultplace.New(cfg)})
	return &tabsRig{st: st, api: a, dir: vault.HeroDir(dir, "Hero")}
}

func tabsItem(i int, code string, q int) vault.Item {
	return vault.Item{Hero: "Hero", Raw: fmt.Sprintf("b1%06x", i), Code: code, Name: code, Quality: q, Ilvl: 20, Identified: true,
		Chain: []string{"misc"}, Found: vault.Found{Time: time.Date(2026, 11, 28, 0, i, 0, 0, time.UTC)}, Value: 100 + i}
}

func (r *tabsRig) get(t *testing.T) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	r.api.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?limit=1", nil))
	if w.Code != 200 {
		t.Fatalf("GET /api/vault: %d %s", w.Code, w.Body)
	}
	return w.Body.Bytes()
}

func (r *tabsRig) post(path string, body map[string]any) (int, []byte) {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.api.PostHandler(watch.AnswerOptions{}, path).ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// lastSeq is the highest seq of the vault log: the runner's seedOut.Seq.
func lastSeq(t *testing.T, dir string) (seq int64, log []byte) {
	t.Helper()
	log, err := os.ReadFile(filepath.Join(dir, vault.LogFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(log), "\n") {
		var e struct {
			Seq int64 `json:"seq"`
		}
		if json.Unmarshal([]byte(l), &e) == nil && e.Seq > seq {
			seq = e.Seq
		}
	}
	return seq, log
}

func version(t *testing.T, body []byte) uint64 {
	t.Helper()
	v, ok := scenario.JSONPath(body, "tabs.version")
	f, isNum := v.(float64)
	if !ok || !isNum {
		t.Fatalf("no tabs.version in %s", body)
	}
	return uint64(f)
}

// Every scenario loads and validates; one that is still pending says what is missing, one that ran has no pending leftovers.
func TestVaultTabsScenariosShape(t *testing.T) {
	for id, s := range loadTabsScenarios(t) {
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", id, err)
		}
		if s.Pending() && len(s.PendingReason) < 40 {
			t.Errorf("%s: pending needs a reason that says what is missing, got %q", id, s.PendingReason)
		}
		if !s.Pending() && s.PendingReason != "" {
			t.Errorf("%s: not pending but carries the reason %q", id, s.PendingReason)
		}
		if len(s.Assert) == 0 {
			t.Errorf("%s: no assertions", id)
		}
	}
}

// Every field path an assertion reads exists in the real reply of the route it names (a guessed path fails here).
func TestVaultTabsScenarioPathsAreRealFields(t *testing.T) {
	r := newTabsRig(t)
	at := func(tab string, x, y, w, h int) *vault.At { return &vault.At{Tab: tab, X: x, Y: y, W: w, H: h} }
	if _, err := r.st.AddAt(tabsItem(1, "rin", 6), at("main", 0, 0, 1, 1), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddAt(tabsItem(2, "cap", 4), at("t1", 0, 0, 2, 2), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.Add(tabsItem(3, "lea", 4)); err != nil { // unplaced: the shelf
		t.Fatal(err)
	}
	if err := r.st.SetTab(vault.Tab{ID: "gems", Kind: "gems", CapTier: 1}, "test: gem tab bought"); err != nil {
		t.Fatal(err)
	}
	if err := r.st.MissWhy(tabsItem(4, "lgl", 6), "nowhere"); err != nil {
		t.Fatal(err)
	}
	vaultBody := r.get(t)
	shop, _ := json.Marshal(watch.VaultShopReply{OK: true, Already: true, Order: &vaultkeep.ShopOrder{State: "done", Price: 1500}})
	locked, _ := json.Marshal(vaultkeep.ShopView{Locked: true})
	cube, _ := json.Marshal(watch.VaultCubeReply{OK: true, Order: &vaultcube.Order{State: "done", Out: []vault.Item{{Code: "gfb"}}}})
	move, _ := json.Marshal(watch.VaultTabsReply{OK: false, Code: "overlap", Version: 3})
	replyBody := map[string][]byte{"/api/vault/shop": shop, "/api/vault/cube": cube, "/api/vault/move": move}
	for id, s := range loadTabsScenarios(t) {
		for _, a := range s.Assert {
			switch a.Kind {
			case scenario.AVaultAPI:
				if _, ok := scenario.JSONPath(vaultBody, a.Path); !ok {
					t.Errorf("%s: vault_api path %q is not a field of GET /api/vault (%s)", id, a.Path, a.Why)
				}
			case scenario.AVaultMissed:
				if _, ok := scenario.JSONPath(vaultBody, "missed.count"); !ok {
					t.Errorf("%s: missed.count is not a field of GET /api/vault", id)
				}
			case scenario.AAPIReply:
				if a.Index == nil || *a.Index >= len(s.Trigger.API) {
					t.Errorf("%s: api_reply index %v has no call", id, a.Index)
					continue
				}
				c := s.Trigger.API[*a.Index]
				doc := replyBody[c.Path]
				if c.Method == "GET" {
					doc = locked
					if c.Path != "/api/vault/shop" && c.Path != "/api/lootfilter" {
						t.Errorf("%s: GET %s: no known reply shape", id, c.Path)
					}
				}
				if a.Path != "" && doc != nil {
					if _, ok := scenario.JSONPath(doc, a.Path); !ok {
						t.Errorf("%s: api_reply path %q is not a field of the reply of %s (%s)", id, a.Path, c.Path, doc)
					}
				}
			}
		}
		for i, c := range s.Trigger.API {
			if c.Method == "GET" && c.Listener != "view" {
				t.Errorf("%s: api[%d]: a GET of the viewer routes must say listener view", id, i)
			}
		}
	}
}

// vault.tabs-move: the whole api script against the real handler and store; the scenario's own assertions must pass.
func TestVaultTabsMoveScenarioReplaysOffline(t *testing.T) {
	s := loadTabsScenarios(t)["vault.tabs-move"]
	r := newTabsRig(t)
	var ids []string
	for i, it := range []vault.Item{tabsItem(1, "cap", 4), tabsItem(2, "cap", 4), tabsItem(3, "lea", 4)} {
		rec, err := r.st.Add(it)
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		ids = append(ids, rec.ID)
	}
	seed, _ := lastSeq(t, r.dir)
	var replies []scenario.APIReply
	for i, c := range s.Trigger.API {
		ver := version(t, r.get(t))
		res := scenario.Resolver{VaultIDs: ids, VaultVer: &ver}
		path, err := res.ResolveString(c.Path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := res.ResolveBody(c.Body)
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		code, raw := r.post(path, body)
		rep := scenario.APIReply{Index: i, Path: path, Status: code, Body: raw}
		var f struct {
			OK      bool   `json:"ok"`
			Already bool   `json:"already"`
			Code    string `json:"code"`
		}
		_ = json.Unmarshal(raw, &f)
		rep.OK, rep.Already, rep.Code = f.OK, f.Already, f.Code
		replies = append(replies, rep)
	}
	_, log := lastSeq(t, r.dir)
	facts := &scenario.VaultFacts{Journal: scenario.BuildJournal(log, seed, nil), API: r.get(t)}
	for _, rec := range r.st.Dump() {
		facts.Records = append(facts.Records, scenario.VaultRecFact{ID: rec.ID, Code: rec.Code, State: string(rec.State)})
	}
	state := scenario.State{Vault: facts, Has: []string{"vault"}, APIReplies: replies}
	for i, res := range scenario.Evaluate(s.Assert, state) {
		if !res.OK {
			t.Errorf("assertion %d (%s): want %s, got %s", i, s.Assert[i].Why, res.Want, res.Got)
		}
	}
	if t.Failed() {
		t.Logf("replies %+v journal %v", replies, facts.Journal)
	}
}

// The journal words of the tab events: a refused move writes nothing, a miss carries its reason, the starter tabs are no result.
func TestTabsJournalWords(t *testing.T) {
	log := `{"seq":1,"ev":"tab","reason":"starter"}
{"seq":2,"ev":"move","moves":[{"id":"a"}]}
{"seq":3,"ev":"miss","reason":"nowhere","item":{"code":"lgl"}}
{"seq":4,"ev":"tab","reason":"player vault shop order 7"}
{"seq":5,"ev":"tabs"}`
	got := strings.Join(scenario.BuildJournal([]byte(log), 0, nil), "|")
	if want := "moved|missed nowhere|tab player vault shop order 7"; got != want {
		t.Fatalf("journal %q want %q", got, want)
	}
	if got := scenario.BuildJournal([]byte(log), 3, nil); len(got) != 1 || got[0] != "tab player vault shop order 7" {
		t.Fatalf("seeding is not a result: %v", got)
	}
}

// A GET call names the viewer listener; the validator refuses another word.
func TestAPICallListenerValidates(t *testing.T) {
	s := loadTabsScenarios(t)["loot.filter-reveal"]
	s.Trigger.API[0].Listener = "elsewhere"
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "listener") {
		t.Fatalf("want a listener error, got %v", err)
	}
}
