package watch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/playcap"
)

type treePayer struct {
	gold, ether int
	err         error
	orders      []string
}

func (p *treePayer) PayGold(_ context.Context, amount int, order string) error {
	if p.err != nil {
		return p.err
	}
	if amount > p.gold {
		return &automation.Refusal{Msg: "Not enough gold saved up."}
	}
	p.gold -= amount
	p.orders = append(p.orders, order)
	return nil
}

func (p *treePayer) SpendEther(key string, amount int) error {
	if amount > p.ether {
		return &automation.Refusal{Msg: "Not enough Ether."}
	}
	p.ether -= amount
	p.orders = append(p.orders, key)
	return nil
}

func treeRig(t *testing.T, hero string, p *treePayer) (*TreeAPI, *automation.Ledger) {
	t.Helper()
	cat, err := automation.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	steps, err := playcap.Steps()
	if err != nil {
		t.Fatal(err)
	}
	base, _ := playcap.Minutes()
	dir := t.TempDir()
	led := &automation.Ledger{Path: filepath.Join(dir, automation.LedgerFile)}
	g := automation.NewGate(cat, led, func() string { return hero }, filepath.Join(dir, "a.json"), func(string) string { return "" })
	g.Buys = &automation.Purchases{Path: filepath.Join(dir, automation.PurchasesFile)}
	tr := &TreeAPI{Gate: g, Steps: steps, CapBase: base, Now: func() time.Time { return time.Unix(1e9, 0) }}
	if p != nil {
		tr.Payer = func() automation.Payer { return p }
	}
	return tr, led
}

func treeGet(t *testing.T, tr *TreeAPI) (TreeView, []byte) {
	t.Helper()
	w := httptest.NewRecorder()
	tr.Handler().ServeHTTP(w, httptest.NewRequest("GET", AutomationTreeRoute, nil))
	if w.Code != 200 {
		t.Fatalf("GET tree: %d %s", w.Code, w.Body)
	}
	var v TreeView
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v, w.Body.Bytes()
}

func treeNodeOf(t *testing.T, v TreeView, id string) TreeNode {
	t.Helper()
	for _, n := range v.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("node %s missing", id)
	return TreeNode{}
}

func TestTreeNodesStatesAndCap(t *testing.T) {
	tr, led := treeRig(t, "Anna", nil)
	v, body := treeGet(t, tr)
	if v.Schema != TreeSchema || len(v.Branches) != 3 {
		t.Fatalf("head: %+v", v)
	}
	vt := treeNodeOf(t, v, "auto_vault_tidy")
	if vt.Kind != "buy" || vt.State != TreeLocked || vt.CanBuy || vt.Why == "" || vt.Price == nil || vt.Price.Currency != "gold" || len(vt.Prices) != 2 || vt.Pos == nil {
		t.Errorf("closed buy row: %+v", vt)
	}
	if aq := treeNodeOf(t, v, "auto_quests"); aq.Kind != "grant" || aq.State != TreeLocked || aq.Feat.Text != "Kill Andariel on Normal" || aq.Feat.Need != 3 || aq.Price != nil || aq.Prereq == nil {
		t.Errorf("grant row: %+v", aq)
	}
	// A planned node: teaser, no text, never buyable.
	var planned TreeNode
	for _, n := range v.Nodes {
		if n.State == TreePlanned {
			planned = n
		}
	}
	if planned.ID == "" || planned.Kind != "teaser" || planned.Teaser == "" || planned.Text != "" || planned.CanBuy {
		t.Errorf("planned row: %+v", planned)
	}
	if v.Cap.BaseMinutes != 30 || v.Cap.Minutes != 30 || v.Cap.Current != "" || v.Cap.NextStep != "andariel_normal" {
		t.Errorf("cap at the base: %+v", v.Cap)
	}
	if s := treeNodeOf(t, v, "duriel_normal"); s.Branch != "cap" || s.CapMinutes != 90 || len(s.Prereq) != 1 || s.Prereq[0] != "andariel_normal" || s.State != TreeLocked {
		t.Errorf("cap step: %+v", s)
	}

	// The hero kills Andariel: the buy row opens, the grant rows and the first cap step are owned.
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	v, _ = treeGet(t, tr)
	if n := treeNodeOf(t, v, "auto_vault_tidy"); n.State != TreeAvailable || !n.CanBuy || n.Why != "" {
		t.Errorf("open buy row: %+v", n)
	}
	if n := treeNodeOf(t, v, "auto_quests"); n.State != TreeOwned || n.Scope != "hero" {
		t.Errorf("owned grant: %+v", n)
	}
	if v.Cap.Current != "andariel_normal" || v.Cap.Minutes != 60 || v.Cap.NextStep != "duriel_normal" {
		t.Errorf("cap after the kill: %+v", v.Cap)
	}
	if ok, _ := tr.Gate.SetSwitch("auto_quests", false); !ok {
		t.Fatal("switch refused")
	}
	if v, _ = treeGet(t, tr); treeNodeOf(t, v, "auto_quests").State != TreeOff {
		t.Error("a switched-off node must read off")
	}
	if len(body) == 0 {
		t.Fatal("empty body")
	}
}

func TestTreeShapeGolden(t *testing.T) {
	tr, led := treeRig(t, "Anna", nil)
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	_, body := treeGet(t, tr)
	checkShape(t, "app-automation-tree", body)
}

func TestTreeUnchangedRoutes(t *testing.T) {
	tr, _ := treeRig(t, "Anna", nil)
	w := httptest.NewRecorder()
	AutomationHandler(tr.Gate).ServeHTTP(w, httptest.NewRequest("GET", "/api/automation", nil))
	if strings.Contains(w.Body.String(), `"nodes"`) || strings.Contains(w.Body.String(), `"branches"`) {
		t.Errorf("/api/automation must keep its shape: %s", w.Body)
	}
}

func treeBuy(tr *TreeAPI, tok, origin, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", AutomationBuyRoute, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if tok != "" {
		r.Header.Set("Authorization", "Bearer "+tok)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	tr.BuyHandler(AnswerOptions{Token: "tok", Origins: []string{"http://ok"}}).ServeHTTP(w, r)
	return w
}

func TestTreeBuyGatesAndRefusals(t *testing.T) {
	p := &treePayer{gold: 5000, ether: 100}
	tr, led := treeRig(t, "Anna", p)
	if w := treeBuy(tr, "", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 401 {
		t.Errorf("no token: %d", w.Code)
	}
	if w := treeBuy(tr, "tok", "http://evil", `{"id":"auto_vault_tidy"}`); w.Code != 403 {
		t.Errorf("foreign origin: %d", w.Code)
	}
	if w := treeBuy(tr, "tok", "", `{"currency":"gold"}`); w.Code != 400 {
		t.Errorf("no id: %d", w.Code)
	}
	if w := treeBuy(tr, "tok", "", `{"id":"x","currency":"gem"}`); w.Code != 400 {
		t.Errorf("bad currency: %d", w.Code)
	}
	if w := treeBuy(tr, "tok", "", `{"id":"nope","currency":"gold"}`); w.Code != 404 {
		t.Errorf("unknown: %d", w.Code)
	}
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 409 || !strings.Contains(w.Body.String(), "Not open yet") {
		t.Errorf("locked row: %d %s", w.Code, w.Body)
	}
	if w := treeBuy(tr, "tok", "", `{"id":"auto_quests","currency":"gold"}`); w.Code != 409 {
		t.Errorf("grant row is not for sale: %d", w.Code)
	}
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	// Two prices and no currency: ask, pay nothing.
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"needsConfirm":true`) || len(p.orders) != 0 {
		t.Errorf("needs confirm: %d %s", w.Code, w.Body)
	}
	p.gold = 10
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 402 || !strings.Contains(w.Body.String(), "Not enough gold saved up.") {
		t.Errorf("payer refusal: %d %s", w.Code, w.Body)
	}
	p.gold = 5000
	w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ok":true`) || len(p.orders) != 1 || p.orders[0] != "automation/auto_vault_tidy/hero/Anna" {
		t.Fatalf("buy: %d %s %v", w.Code, w.Body, p.orders)
	}
	checkShape(t, "app-automation-buy", w.Body.Bytes())
	var rep struct {
		Node TreeNode `json:"node"`
	}
	json.Unmarshal(w.Body.Bytes(), &rep)
	if rep.Node.State != TreeOwned {
		t.Errorf("node after buy: %+v", rep.Node)
	}
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 409 || !strings.Contains(w.Body.String(), "Already yours") {
		t.Errorf("second buy: %d %s", w.Code, w.Body)
	}
}

func TestTreeBuyNoPayerAndOtherHero(t *testing.T) {
	tr, led := treeRig(t, "Anna", nil)
	led.Record("Anna", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 503 {
		t.Errorf("no payer: %d %s", w.Code, w.Body)
	}
	// Ether buys for the account: a second hero (another class) sees it owned; gold does not carry over.
	p := &treePayer{gold: 5000, ether: 100}
	tr.Payer = func() automation.Payer { return p }
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"ether"}`); w.Code != 200 {
		t.Fatalf("ether: %d %s", w.Code, w.Body)
	}
	hero := "Bea"
	tr.Gate.Hero = func() string { return hero }
	v, _ := treeGet(t, tr)
	if n := treeNodeOf(t, v, "auto_vault_tidy"); n.State != TreeOwned || n.Scope != "account" {
		t.Errorf("second hero after an Ether buy: %+v", n)
	}
	p.err = errors.New("boom")
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 409 {
		t.Errorf("already owned wins over the payer: %d", w.Code)
	}
}

func TestTreeBuyOtherClassHeroGoldIsPerHero(t *testing.T) {
	p := &treePayer{gold: 5000}
	tr, led := treeRig(t, "Pala", p) // a Paladin hero
	led.Record("Pala", automation.Feat{Kind: "boss_killed", Boss: "andariel", Difficulty: 0}, false, time.Now())
	if w := treeBuy(tr, "tok", "", `{"id":"auto_vault_tidy","currency":"gold"}`); w.Code != 200 {
		t.Fatalf("buy: %d %s", w.Code, w.Body)
	}
	hero := "Sorc"
	tr.Gate.Hero = func() string { return hero }
	v, _ := treeGet(t, tr)
	if n := treeNodeOf(t, v, "auto_vault_tidy"); n.State != TreeAvailable || !n.CanBuy {
		t.Errorf("a new hero does not inherit a gold buy: %+v", n)
	}
}

func TestTreeRoutesServed(t *testing.T) {
	tr, _ := treeRig(t, "Anna", nil)
	o := ServeOptions{Automation: tr.Gate}
	got := o.treeAPI()
	if got == nil || len(got.Steps) == 0 {
		t.Fatalf("treeAPI: %+v", got)
	}
	if (ServeOptions{}).treeAPI() != nil {
		t.Error("no gate, no tree")
	}
	_ = http.StatusOK
}
