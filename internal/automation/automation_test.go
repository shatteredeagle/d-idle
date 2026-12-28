package automation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/quest"
)

func baalWords(norm, nm bool) quest.Reader {
	ms := &quest.MapSource{Ev: quest.EvSave}
	w := func(done bool) uint16 {
		if done {
			return 0x8001
		}
		return 0
	}
	ms.Set(0, quest.BaalQuest, w(norm))
	ms.Set(1, quest.BaalQuest, w(nm))
	return quest.NewReader(ms)
}

func gateFor(t *testing.T, hero string, dev bool) (*Gate, *Ledger) {
	t.Helper()
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	led := &Ledger{Path: filepath.Join(dir, LedgerFile)}
	env := func(string) string { return "" }
	if dev {
		env = func(k string) string {
			if k == DevEnv {
				return "1"
			}
			return ""
		}
	}
	return NewGate(cat, led, func() string { return hero }, filepath.Join(dir, "automation.json"), env), led
}

func active(g *Gate) map[string]bool {
	m := map[string]bool{}
	for _, s := range g.Statuses() {
		m[s.ID] = s.Active
	}
	return m
}

func TestLockedByDefault(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	if a := active(g); a["auto_equip"] || a["auto_quests"] || g.Knobs() != nil {
		t.Fatalf("a fresh hero has automations on: %v %v", a, g.Knobs())
	}
	for _, s := range g.Statuses() {
		if s.Need != 3 || s.Have != 0 || s.UnlockText == "" {
			t.Errorf("progress wrong: %+v", s)
		}
	}
}

func TestHeroUnlockByQuestRecord(t *testing.T) {
	g, led := gateFor(t, "Anna", false)
	// Andariel dead on Normal only (ADR 0040, owner 2026-12-27): quests unlock, equip does not.
	added, err := g.Observe(andarielWord(0x0002, 0), false, time.Unix(1e9, 0))
	if err != nil || len(added) != 1 {
		t.Fatalf("observe: %v %v", added, err)
	}
	if a := active(g); !a["auto_quests"] || a["auto_equip"] || a["auto_vault_tidy"] {
		t.Fatalf("hero unlock: %v", a)
	}
	if k := g.Knobs(); k["quests.autoAll"] != 1 || k["resource.gearDecisions"] != 0 {
		t.Errorf("knobs %v", k)
	}
	if _, err := g.Observe(baalWords(true, true), false, time.Unix(1e9, 0)); err != nil {
		t.Fatal(err)
	}
	if a := active(g); !a["auto_equip"] {
		t.Fatalf("nightmare Baal unlocks auto-equip: %v", a)
	}
	// Observed twice: one line per hero and feat.
	if added, _ := g.Observe(baalWords(true, true), false, time.Unix(1e9, 0)); len(added) != 0 {
		t.Errorf("duplicate written: %v", added)
	}
	if es, _ := led.Entries(); len(es) != 3 { // Andariel Normal, Baal Normal (a planned row's feat, kept for the account), Baal Nightmare
		t.Errorf("ledger %v", es)
	}
	// Another hero of the account is not unlocked by it.
	g2 := NewGate(g.Cat, led, func() string { return "Bea" }, "", nil)
	if a := active(g2); a["auto_equip"] || a["auto_quests"] {
		t.Errorf("one hero's feat unlocked another: %v", a)
	}
}

func TestProxyEvidenceDoesNotCount(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	ms := &quest.MapSource{Ev: quest.EvProxy}
	ms.Set(0, quest.BaalQuest, 0x8001)
	if added, _ := g.Observe(quest.NewReader(ms), false, time.Now()); len(added) != 0 {
		t.Errorf("a proxy counted: %v", added)
	}
}

func TestAccountUnlockAndDeletedHeroes(t *testing.T) {
	g, led := gateFor(t, "Newbie", false)
	for _, h := range []string{"H1", "H2"} {
		for _, f := range g.Cat.Feats() {
			led.Record(h, f, false, time.Now())
		}
	}
	if a := active(g); a["auto_equip"] {
		t.Fatalf("2 of 3 heroes must not unlock: %v", a)
	}
	for _, s := range g.Statuses() {
		if s.Have != 2 {
			t.Errorf("progress %+v", s)
		}
	}
	// A hardcore hero counts like any other; heroes that no longer exist stay in the ledger (the ledger never shrinks).
	for _, f := range g.Cat.Feats() {
		led.Record("H3", f, true, time.Now())
	}
	for _, s := range g.Statuses() {
		if s.Kind == KindBuy { // a feat only opens a buy row, however many heroes have it
			if s.Unlocked || !s.Open {
				t.Errorf("buy row open but not on: %+v", s)
			}
			continue
		}
		if !s.Unlocked || s.Scope != ScopeAccount {
			t.Errorf("3 heroes unlock the account from clvl 1: %+v", s)
		}
	}
	if k := g.Knobs(); k["resource.gearDecisions"] != 1 || k["quests.autoAll"] != 1 {
		t.Errorf("knobs %v", k)
	}
}

// The vault tidy row (card vaulttab, ADR 0046 item 5): a buy row, closed by default, opened by Andariel on Normal, on only after a
// purchase (the Bought hook of card ladderspend), then a per-hero switch with the laid knob loot.vaultTidyAuto; dev unlocks it.
func TestVaultTidyRow(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	a, ok := g.Cat.Find("auto_vault_tidy")
	if !ok || a.Knobs["loot.vaultTidyAuto"] != 1 || a.Note == "" || a.UnlockText == "" || a.Kind != KindBuy || len(a.Prices) != 2 || a.PricesNote == "" {
		t.Fatalf("row %+v %v", a, ok)
	}
	if active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 0 {
		t.Fatal("locked by default")
	}
	if ok, _ := g.SetSwitch("auto_vault_tidy", false); ok {
		t.Fatal("a locked automation has no switch")
	}
	g.Observe(baalWords(true, false), false, time.Now()) // the old stand-in rung: Baal on Normal opens nothing now
	if st := statusOf(g, "auto_vault_tidy"); st.Open || st.Unlocked {
		t.Fatalf("Baal on Normal is not the rung any more: %+v", st)
	}
	g.Observe(andarielWord(0x0002, 0), false, time.Now())
	if st := statusOf(g, "auto_vault_tidy"); !st.Open || st.Unlocked || active(g)["auto_vault_tidy"] {
		t.Fatalf("Andariel opens it, nothing bought: %+v", st)
	}
	bought := true
	g.Bought = func(id string) bool { return bought && id == "auto_vault_tidy" }
	if !active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 1 {
		t.Fatalf("unlocked: %v %v", active(g), g.Knobs())
	}
	if ok, err := g.SetSwitch("auto_vault_tidy", false); !ok || err != nil || active(g)["auto_vault_tidy"] || g.Knobs()["loot.vaultTidyAuto"] != 0 {
		t.Fatalf("per-hero switch: %v %v %v", ok, err, g.Knobs())
	}
	d, _ := gateFor(t, "Bea", true)
	if !active(d)["auto_vault_tidy"] {
		t.Fatal("DIDLE_DEV unlocks it")
	}
}

func TestSwitchOffAndOn(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	if ok, _ := g.SetSwitch("auto_equip", false); ok {
		t.Fatal("a locked automation has no switch")
	}
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(0, quest.BaalQuest, 0x8001)
	ms.Set(1, quest.BaalQuest, 0x8001)
	ms.Set(0, quest.AndarielQuest, 0x0002)
	g.Observe(quest.NewReader(ms), false, time.Now())
	if s := g.Signature(); s != "auto_quests,auto_merc,auto_equip," {
		t.Fatalf("signature %q", s)
	}
	if ok, err := g.SetSwitch("auto_equip", false); !ok || err != nil {
		t.Fatalf("switch: %v %v", ok, err)
	}
	if a := active(g); a["auto_equip"] || !a["auto_quests"] {
		t.Errorf("after off: %v", a)
	}
	if k := g.Knobs(); k["resource.gearDecisions"] != 0 || k["quests.autoAll"] != 1 {
		t.Errorf("knobs after off: %v", k)
	}
	g.SetSwitch("auto_equip", true)
	if a := active(g); !a["auto_equip"] {
		t.Errorf("after on: %v", a)
	}
	if ok, _ := g.SetSwitch("nope", true); ok {
		t.Error("unknown id accepted")
	}
}

func TestDevOverrideLeavesLedgerAlone(t *testing.T) {
	g, led := gateFor(t, "Anna", true)
	if a := active(g); !a["auto_equip"] || !a["auto_quests"] {
		t.Fatalf("dev: %v", a)
	}
	if _, err := os.Stat(led.Path); err == nil {
		t.Error("dev mode wrote the ledger")
	}
}

func TestCatalogFailsClosed(t *testing.T) {
	for name, body := range map[string]string{
		"empty":    `{"schema":"unlock.automations/1","account_heroes":3,"automations":[]}`,
		"no knobs": `{"schema":"unlock.automations/1","account_heroes":3,"automations":[{"id":"a","title":"A","unlock_text":"u","feat":{"kind":"boss_killed","boss":"baal","difficulty":0}}]}`,
		"n zero":   `{"schema":"unlock.automations/1","account_heroes":0,"automations":[{"id":"a","title":"A","unlock_text":"u","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"x":1}}]}`,
		"unknown":  `{"schema":"unlock.automations/1","account_heroes":3,"extra":1,"automations":[]}`,
	} {
		if _, err := Parse([]byte(body)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestHardcoreCountsDouble(t *testing.T) {
	cases := []struct {
		name  string
		heros map[string]bool // hero -> hardcore
		raw   string          // extra ledger lines without a mode field
		have  int
		acct  bool
	}{
		{"softcore only needs 3", map[string]bool{"A": false, "B": false}, "", 2, false},
		{"three softcore", map[string]bool{"A": false, "B": false, "C": false}, "", 3, true},
		{"one hardcore one softcore", map[string]bool{"A": true, "B": false}, "", 3, true},
		{"two hardcore", map[string]bool{"A": true, "B": true}, "", 4, true},
		{"one hardcore alone", map[string]bool{"A": true}, "", 2, false},
		{"missing mode field is softcore", map[string]bool{"A": true}, `{"hero":"Old","feat":"%s","at":"2026-12-01T00:00:00Z"}` + "\n", 3, true},
	}
	for _, c := range cases {
		g, led := gateFor(t, "Newbie", false)
		f := g.Cat.Feats()[0]
		for h, hc := range c.heros {
			led.Record(h, f, hc, time.Now())
		}
		if c.raw != "" {
			fh, _ := os.OpenFile(led.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			fmt.Fprintf(fh, c.raw, f.Key())
			fh.Close()
		}
		for _, a := range g.Cat.Automations {
			if a.Feat.Key() != f.Key() || a.Kind == KindBuy {
				continue
			}
			for _, s := range g.Statuses() {
				if s.ID != a.ID {
					continue
				}
				if s.Have != c.have || (s.Scope == ScopeAccount) != c.acct {
					t.Errorf("%s: %+v want have %d account %v", c.name, s, c.have, c.acct)
				}
			}
		}
	}
	cat, _ := Parse([]byte(`{"schema":"unlock.automations/1","account_heroes":3,"automations":[{"id":"x","title":"x","unlock_text":"x","kind":"grant","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"a":1}}]}`))
	if cat.HardcoreWeight != 2 {
		t.Errorf("default weight %d", cat.HardcoreWeight)
	}
}

func statusOf(g *Gate, id string) Status {
	for _, s := range g.Statuses() {
		if s.ID == id {
			return s
		}
	}
	return Status{}
}

// The shipped tree data (ADR 0046): the four rows by kind, every buy row priced in gold per hero and Ether per account with the
// PLACEHOLDER note, every edge and cell valid (Parse checks them), the planned rows lay no knob and are never unlocked.
func TestShippedKindsAndTree(t *testing.T) {
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"auto_quests": KindGrant, "auto_merc": KindGrant, "auto_equip": KindGrant, "auto_vault_tidy": KindBuy}
	for id, k := range want {
		if a, ok := cat.Find(id); !ok || a.Kind != k || a.Pos == nil {
			t.Errorf("%s: %+v %v, want kind %s with a pos", id, a, ok, k)
		}
	}
	for _, p := range cat.Planned {
		buyOK := p.Kind == KindBuy && len(p.Prices) == 2 && strings.Contains(p.PricesNote, "PLACEHOLDER")
		grantOK := p.Kind == KindGrant && len(p.Prices) == 0
		if !(buyOK || grantOK) || p.Pos == nil {
			t.Errorf("planned %s: %+v", p.ID, p)
		}
	}
	g, _ := gateFor(t, "Anna", true) // dev unlocks every automation; a planned row is not one
	if len(g.Statuses()) != len(cat.Automations) {
		t.Errorf("statuses list planned rows: %d", len(g.Statuses()))
	}
}

func TestParseRejectsBadKindsAndEdges(t *testing.T) {
	row := func(extra string) []byte {
		return []byte(`{"schema":"unlock.automations/1","account_heroes":3,"automations":[{"id":"a","title":"a","unlock_text":"u","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"k":1}` + extra + `},{"id":"b","title":"b","unlock_text":"u","kind":"grant","feat":{"kind":"boss_killed","boss":"baal","difficulty":0},"knobs":{"k":1},"prereq":["a"]}]}`)
	}
	for name, extra := range map[string]string{
		"no kind":            ``,
		"unknown kind":       `,"kind":"rent"`,
		"buy without price":  `,"kind":"buy"`,
		"grant with price":   `,"kind":"grant","prices":[{"currency":"gold","amount":5,"scope":"hero"}]`,
		"gold per account":   `,"kind":"buy","prices":[{"currency":"gold","amount":5,"scope":"account"}]`,
		"zero amount":        `,"kind":"buy","prices":[{"currency":"ether","amount":0,"scope":"account"}]`,
		"bad branch":         `,"kind":"grant","branch":"sky"`,
		"edge to a stranger": `,"kind":"grant","prereq":["zz"]`,
		"cycle":              `,"kind":"grant","prereq":["b"]`,
		"shared cell":        `,"kind":"grant","pos":{"col":0,"row":0}`,
	} {
		in := row(extra)
		if name == "shared cell" { // b takes the same cell as a
			in = []byte(strings.Replace(string(in), `"prereq":["a"]`, `"prereq":["a"],"pos":{"col":0,"row":0}`, 1))
		}
		if _, err := Parse(in); err == nil {
			t.Errorf("%s: Parse accepted it", name)
		}
	}
	if _, err := Parse(row(`,"kind":"grant"`)); err != nil {
		t.Errorf("a valid pair: %v", err)
	}
}

// ADR 0046 item 4: a cap step reads the ledger through HasFeat (the hero's own feat, or the account's at N points), and the
// extra feats are kept in the ledger when their boss has a kill word (Baal on Hell today), never an error for the others.
func TestHasFeatAndExtraFeats(t *testing.T) {
	g, led := gateFor(t, "Anna", false)
	hell := Feat{Kind: "boss_killed", Boss: "baal", Difficulty: 2}
	duriel := Feat{Kind: "boss_killed", Boss: "duriel", Difficulty: 0}
	g.ExtraFeats = []Feat{hell, duriel}
	if g.HasFeat(hell) {
		t.Fatal("no feat yet")
	}
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(2, quest.BaalQuest, 0x8001)
	if _, err := g.Observe(quest.NewReader(ms), false, time.Now()); err != nil {
		t.Fatalf("an unreadable extra boss must not fail the scan: %v", err)
	}
	if !g.HasFeat(hell) || g.HasFeat(duriel) {
		t.Fatalf("hell %v duriel %v", g.HasFeat(hell), g.HasFeat(duriel))
	}
	other := NewGate(g.Cat, led, func() string { return "Bea" }, "", func(string) string { return "" })
	if other.HasFeat(hell) {
		t.Fatal("one hero's feat is not another's")
	}
	led.Record("H2", hell, false, time.Now())
	led.Record("H3", hell, true, time.Now())
	if !other.HasFeat(hell) {
		t.Fatal("the feat counting 3 is the account's")
	}
}

type fakePayer struct {
	gold, ether int
	keys        map[string]bool
	calls       int
}

func (f *fakePayer) PayGold(_ context.Context, n int, order string) error {
	f.calls++
	if f.keys[order] {
		return nil
	}
	if f.gold < n {
		return errors.New("short on gold")
	}
	f.gold -= n
	f.keys[order] = true
	return nil
}

func (f *fakePayer) SpendEther(key string, n int) error {
	f.calls++
	if f.keys[key] {
		return nil
	}
	if f.ether < n {
		return errors.New("short on ether")
	}
	f.ether -= n
	f.keys[key] = true
	return nil
}

func buyGate(t *testing.T, hero string) (*Gate, *Ledger, string) {
	t.Helper()
	dir := t.TempDir()
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	led := &Ledger{Path: filepath.Join(dir, LedgerFile)}
	g := NewGate(cat, led, func() string { return hero }, "", func(string) string { return "" })
	g.Buys = &Purchases{Path: filepath.Join(dir, PurchasesFile)}
	return g, led, dir
}

// ADR 0046 items 2 and 3: a feat opens a buy row for every hero; gold buys it for the hero who pays, Ether for the account;
// a short wallet buys nothing; a retry pays once; another hero does not inherit a gold purchase.
func TestBuyRowGoldAndEther(t *testing.T) {
	g, led, dir := buyGate(t, "Anna")
	tidy, _ := g.Cat.Find("auto_vault_tidy")
	price := map[string]int{}
	for _, pr := range tidy.Prices {
		price[pr.Currency] = pr.Amount
	}
	p := &fakePayer{gold: price["gold"] + 2000, ether: price["ether"] + 2, keys: map[string]bool{}}
	ctx := context.Background()
	if _, err := g.Buy(ctx, "auto_vault_tidy", "gold", p, time.Now()); err != ErrNotOpen {
		t.Fatalf("closed row: %v", err)
	}
	led.Record("Zed", Feat{Kind: "boss_killed", Boss: "andariel"}, false, time.Now()) // another hero of the account did the feat
	if st := statusOf(g, "auto_vault_tidy"); !st.Open || st.Unlocked {
		t.Fatalf("any hero's feat opens it for every hero: %+v", st)
	}
	if _, err := g.Buy(ctx, "auto_quests", "gold", p, time.Now()); err != ErrNotBuyable {
		t.Errorf("grant row: %v", err)
	}
	if _, err := g.Buy(ctx, "nope", "gold", p, time.Now()); err != ErrUnknownRow {
		t.Errorf("unknown: %v", err)
	}
	if _, err := g.Buy(ctx, "auto_vault_tidy", "silver", p, time.Now()); err != ErrNoPrice {
		t.Errorf("no such currency: %v", err)
	}
	short := &fakePayer{gold: 5, keys: map[string]bool{}}
	if _, err := g.Buy(ctx, "auto_vault_tidy", "gold", short, time.Now()); err == nil || statusOf(g, "auto_vault_tidy").Unlocked {
		t.Fatalf("a short wallet must buy nothing: %v", err)
	}
	r, err := g.Buy(ctx, "auto_vault_tidy", "gold", p, time.Now())
	if err != nil || r.Amount != price["gold"] || r.Scope != "hero" || p.gold != 2000 {
		t.Fatalf("gold buy: %+v %v gold left %d", r, err, p.gold)
	}
	if st := statusOf(g, "auto_vault_tidy"); !st.Unlocked || st.Scope != ScopeHero || !st.Active || g.Knobs()["loot.vaultTidyAuto"] != 1 {
		t.Fatalf("bought: %+v", st)
	}
	if _, err := g.Buy(ctx, "auto_vault_tidy", "gold", p, time.Now()); err != ErrAlreadyOwn {
		t.Errorf("second buy: %v", err)
	}
	// A crash between the payment and the ledger line: the retry pays once (the key books once).
	os.Remove(filepath.Join(dir, PurchasesFile))
	if _, err := g.Buy(ctx, "auto_vault_tidy", "gold", p, time.Now()); err != nil || p.gold != 2000 {
		t.Fatalf("retry paid again: %v gold %d", err, p.gold)
	}
	// Another hero has not bought it; Ether buys it for the account, so every hero has it.
	g2 := NewGate(g.Cat, led, func() string { return "Bea" }, "", func(string) string { return "" })
	g2.Buys = g.Buys
	if st := statusOf(g2, "auto_vault_tidy"); st.Unlocked || !st.Open {
		t.Fatalf("a gold buy is the hero's: %+v", st)
	}
	if _, err := g2.Buy(ctx, "auto_vault_tidy", "ether", p, time.Now()); err != nil || p.ether != 2 {
		t.Fatalf("ether buy: %v ether %d", err, p.ether)
	}
	g3 := NewGate(g.Cat, led, func() string { return "Cyd" }, "", func(string) string { return "" })
	g3.Buys = g.Buys
	if st := statusOf(g3, "auto_vault_tidy"); !st.Unlocked || st.Scope != ScopeAccount {
		t.Fatalf("ether is account-wide: %+v", st)
	}
	if _, err := g.Buy(ctx, "auto_vault_tidy", "gold", nil, time.Now()); err != ErrAlreadyOwn {
		t.Errorf("owned beats no payer: %v", err)
	}
}

func TestBuyNeedsHeroPayerAndOffDev(t *testing.T) {
	g, led, _ := buyGate(t, "")
	led.Record("Zed", Feat{Kind: "boss_killed", Boss: "andariel"}, false, time.Now())
	p := &fakePayer{gold: 99999, ether: 99, keys: map[string]bool{}}
	if _, err := g.Buy(context.Background(), "auto_vault_tidy", "gold", p, time.Now()); err != ErrNoHero || p.calls != 0 {
		t.Errorf("gold needs a hero: %v", err)
	}
	if _, err := g.Buy(context.Background(), "auto_vault_tidy", "ether", nil, time.Now()); err != ErrNoPayer {
		t.Errorf("no payer: %v", err)
	}
	g.Dev = true
	if _, err := g.Buy(context.Background(), "auto_vault_tidy", "ether", p, time.Now()); err != ErrDevUnlocked {
		t.Errorf("dev: %v", err)
	}
}

// Owner pricing 2026-12-27: the gold column is hours to afford at about 430 gold per hour; Ether is still a placeholder.
func TestShippedGoldPrices(t *testing.T) {
	cat, _ := Shipped()
	want := map[string]int{"auto_vault_tidy": 900, "route_picker": 1300, "merc_swap": 2200, "auto_cube": 3400, "route_rotations": 5200, "auto_gamble": 7800, "auto_imbue": 10300, "auto_runewords": 10300}
	gold := func(ps []Price) int {
		for _, p := range ps {
			if p.Currency == "gold" {
				return p.Amount
			}
		}
		return 0
	}
	got := map[string]int{}
	for _, a := range cat.Automations {
		got[a.ID] = gold(a.Prices)
	}
	for _, p := range cat.Planned {
		got[p.ID] = gold(p.Prices)
	}
	for id, n := range want {
		if got[id] != n {
			t.Errorf("%s gold %d, want %d", id, got[id], n)
		}
	}
}

// Owner 2026-12-27: the difficulty steps are two PLANNED grant nodes with no engine. Every planned node carries the state
// "planned"; the gate never lists it, never lays a knob for it and a dev unlock does not turn it on.
func TestPlannedNodesHaveNoEngine(t *testing.T) {
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Planned{}
	for _, p := range cat.Planned {
		byID[p.ID] = p
		if p.State != StatePlanned {
			t.Errorf("%s state %q, want planned", p.ID, p.State)
		}
	}
	nm, hell := byID["difficulty_step_nm"], byID["difficulty_step_hell"]
	if nm.Kind != KindGrant || nm.Feat.Boss != "baal" || nm.Feat.Difficulty != 0 || len(nm.Prereq) != 1 || nm.Prereq[0] != "auto_imbue" {
		t.Errorf("nightmare step: %+v", nm)
	}
	if hell.Kind != KindGrant || hell.Feat.Boss != "baal" || hell.Feat.Difficulty != 1 || len(hell.Prereq) != 1 || hell.Prereq[0] != "difficulty_step_nm" {
		t.Errorf("hell step: %+v", hell)
	}
	if nm.Pos == nil || hell.Pos == nil || nm.Branch != BranchAutomation || hell.Branch != BranchAutomation {
		t.Errorf("pos/branch: %+v %+v", nm, hell)
	}
	g, led := gateFor(t, "Anna", true)
	for _, s := range g.Statuses() {
		if _, planned := byID[s.ID]; planned {
			t.Errorf("planned node %s listed as a status", s.ID)
		}
	}
	for k := range g.Knobs() {
		for _, p := range cat.Planned {
			if k == p.ID {
				t.Errorf("knob %s laid for a planned node", k)
			}
		}
	}
	// The feat is kept in the ledger even so (Baal on Normal and Nightmare are readable), so the achievement exists later.
	g2, _ := gateFor(t, "Anna", false)
	g2.Ledger = led
	if _, err := g2.Observe(baalWords(true, true), false, time.Now()); err != nil {
		t.Fatal(err)
	}
	es, _ := led.Entries()
	for _, d := range []int{0, 1} {
		if len(Heroes(es, Feat{Kind: "boss_killed", Boss: "baal", Difficulty: d})) != 1 {
			t.Errorf("Baal difficulty %d is not kept in the ledger", d)
		}
	}
}
