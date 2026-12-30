package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/ether"
	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/vault"
)

// fakeGame is a hero as far as the seeding sees it: debug give adds an item, item vault removes it, item equip wears it.
type fakeGame struct {
	next    int
	items   []*fakeItem
	lines   []string
	dupes   bool   // every give of a code rolls the same bytes
	noEquip bool   // the equip verb answers ok and does nothing
	noGive  bool   // the give verb answers ok and creates nothing
	attrs   [4]int // base str, dex, vit, ene (`dump stats`); debug stat 0..3 writes them
}

type fakeItem struct {
	id      int
	code    string
	quality int
	unid    bool
	loc     int // 0 pack, 1 worn
	roll    int
}

func (g *fakeGame) Do(_ context.Context, line string) (*d2dctl.Reply, error) {
	g.lines = append(g.lines, line)
	f := strings.Fields(line)
	switch {
	case len(f) >= 3 && f[0] == "debug" && f[1] == "give":
		if g.noGive {
			break
		}
		g.next++
		it := &fakeItem{id: 100 + g.next, code: f[2], quality: 2, roll: g.next}
		if g.dupes {
			it.roll = 0
		}
		for _, w := range f[3:] {
			switch {
			case w == "unid":
				it.unid = true
			case strings.HasPrefix(w, "q"):
				it.quality, _ = strconv.Atoi(w[1:])
				// a magic item of a later give rolls other affixes even when dupes is on
				if it.quality == 4 {
					it.roll = g.next
				}
			}
		}
		g.items = append(g.items, it)
	case len(f) == 4 && f[0] == "debug" && f[1] == "stat" && f[2] >= "0" && f[2] <= "3":
		v, _ := strconv.Atoi(f[3])
		g.attrs[map[string]int{"0": 0, "2": 1, "3": 2, "1": 3}[f[2]]] = v
	case len(f) == 3 && f[0] == "item" && f[1] == "vault":
		id, _ := strconv.Atoi(f[2])
		for i, it := range g.items {
			if it.id == id {
				g.items = append(g.items[:i], g.items[i+1:]...)
				break
			}
		}
	case len(f) == 4 && f[0] == "item" && f[1] == "equip":
		id, _ := strconv.Atoi(f[2])
		for _, it := range g.items {
			if it.id == id && !g.noEquip {
				it.loc = 1
			}
		}
	}
	return &d2dctl.Reply{Rest: "ok"}, nil
}

func (g *fakeGame) BaseAttrs(context.Context) ([4]int, bool, error) { return g.attrs, true, nil }

func (g *fakeGame) Step(context.Context, int) (d2dctl.ClockInfo, error) {
	return d2dctl.ClockInfo{}, nil
}

func (g *fakeGame) Items(context.Context) ([]d2dctl.Item, *d2dctl.Reply, error) {
	var out []d2dctl.Item
	for _, it := range g.items {
		out = append(out, d2dctl.Item{Code: it.code, Attrs: map[string]string{"id": strconv.Itoa(it.id), "loc": strconv.Itoa(it.loc)}})
	}
	return out, nil, nil
}

func (g *fakeGame) ItemFull(_ context.Context, _ int) ([]d2dctl.VaultRecord, error) {
	var out []d2dctl.VaultRecord
	for _, it := range g.items {
		r := d2dctl.FakeRecord(it.id, it.code, it.quality, 12, fmt.Sprint("roll", it.roll))
		r.Identified = !it.unid
		r.Props = "res-fire:0:" + strconv.Itoa(10+it.roll)
		out = append(out, r)
	}
	return out, nil
}

func chainStub() (chainFunc, error) {
	return func(code string) ([]string, string) { return []string{"helm", "armo"}, "Name of " + code }, nil
}

func seedScenario(class string, pre scenario.Pre) scenario.Scenario {
	return scenario.Scenario{ID: "seedtest", Pre: pre, Matrix: scenario.Matrix{Classes: []string{class}, Seeds: []int64{11}}}
}

func TestApplySeedsVaultAndWorn(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		t.Run(class, func(t *testing.T) {
			dir := t.TempDir()
			g := &fakeGame{}
			s := seedScenario(class, scenario.Pre{
				Worn:  []scenario.WornItem{{Code: "cap", Slot: "head", Quality: 2}},
				Vault: &scenario.VaultSeed{Count: 2, Pinned: 1, Items: []scenario.VaultIt{{Code: "cap", Quality: 4, Unid: true}, {Code: "rin", Quality: 4}}},
			})
			su, err := scenario.BuildSetup(s, class, 11)
			if err != nil {
				t.Fatal(err)
			}
			hero := scenario.HeroName(s.ID, class, 11)
			ledger := filepath.Join(dir, "ledger.jsonl")
			out, err := applySeeds(context.Background(), g, su, ledger, dir, chainStub, hero)
			if err != nil {
				t.Fatal(err)
			}
			if len(out.VaultIDs) != 4 || out.Seq < 5 {
				t.Fatalf("ids %v seq %d (4 adds and one pin make 5 events)", out.VaultIDs, out.Seq)
			}
			// the worn helm stays on the hero, the vault records left it
			if len(g.items) != 1 || g.items[0].loc != 1 || g.items[0].code != "cap" {
				t.Fatalf("hero carries %+v, want one worn cap", g.items)
			}
			st, err := vault.OpenHero(filepath.Join(dir, "vaults"), hero, vault.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			r0, ok := st.Get(out.VaultIDs[0])
			if !ok || r0.Identified || r0.Sealed == "" || r0.Props != "" || r0.Code != "cap" || len(r0.Chain) == 0 {
				t.Fatalf("unidentified record 0 = %+v", r0)
			}
			r1, _ := st.Get(out.VaultIDs[1])
			if !r1.Identified || r1.Props == "" {
				t.Fatalf("identified record 1 = %+v", r1)
			}
			if r0.Pin != true || r1.Pin {
				t.Fatalf("pin: record 0 %v record 1 %v, want only the first", r0.Pin, r1.Pin)
			}
			lf, _ := os.ReadFile(ledger)
			for _, want := range []string{"item equip 101 1", "SETUP: scenario seedtest (" + class + ", seed 11)", "item vault"} {
				if !strings.Contains(string(lf), want) {
					t.Errorf("ledger lacks %q:\n%s", want, lf)
				}
			}
		})
	}
}

func TestApplySeedsMustFail(t *testing.T) {
	cases := []struct {
		name string
		g    *fakeGame
		pre  scenario.Pre
		want string
	}{
		{"equip verb that does nothing", &fakeGame{noEquip: true}, scenario.Pre{Worn: []scenario.WornItem{{Code: "cap", Slot: "head"}}}, "not worn"},
		{"give that creates nothing", &fakeGame{noGive: true}, scenario.Pre{Worn: []scenario.WornItem{{Code: "cap", Slot: "head"}}}, "no new cap"},
		{"vault give that creates nothing", &fakeGame{noGive: true}, scenario.Pre{Vault: &scenario.VaultSeed{Items: []scenario.VaultIt{{Code: "cap"}}}}, "no new cap"},
		{"a named duplicate is an error", &fakeGame{dupes: true}, scenario.Pre{Vault: &scenario.VaultSeed{Items: []scenario.VaultIt{{Code: "cap", N: 2}}}}, "identical item"},
	}
	for _, class := range []string{"Paladin", "Sorceress"} {
		for _, c := range cases {
			t.Run(class+"/"+c.name, func(t *testing.T) {
				su, err := scenario.BuildSetup(seedScenario(class, c.pre), class, 3)
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				_, err = applySeeds(context.Background(), c.g, su, filepath.Join(dir, "l"), dir, chainStub, "PgX")
				if err == nil || !strings.Contains(err.Error(), c.want) {
					t.Fatalf("error %v, want it to mention %q", err, c.want)
				}
			})
		}
	}
}

func TestApplySeedsFillersAreDistinct(t *testing.T) {
	dir := t.TempDir()
	g := &fakeGame{dupes: true}
	n := len(scenario.FillerCodes) + 5 // past one round: the second round is magic
	su, err := scenario.BuildSetup(seedScenario("Sorceress", scenario.Pre{Vault: &scenario.VaultSeed{Count: n, Quality: "normal"}}), "Sorceress", 3)
	if err != nil {
		t.Fatal(err)
	}
	out, err := applySeeds(context.Background(), g, su, filepath.Join(dir, "l"), dir, chainStub, "PgFill")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, id := range out.VaultIDs {
		seen[id] = true
	}
	if len(out.VaultIDs) != n || len(seen) != n || len(g.items) != 0 {
		t.Fatalf("%d ids (%d distinct), hero carries %d items; want %d, %d, 0", len(out.VaultIDs), len(seen), len(g.items), n, n)
	}
}

func TestSeedEtherCreditsTheWallet(t *testing.T) {
	state := t.TempDir()
	if err := seedEther(state, 35); err != nil {
		t.Fatal(err)
	}
	w, err := ether.Open(filepath.Join(state, "currency"), ether.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if b, err := w.Balance(); err != nil || b != 35 {
		t.Fatalf("balance %d, %v; want 35", b, err)
	}
	if err := seedEther(t.TempDir(), 0); err != nil {
		t.Fatal(err)
	}
}

// templated calls: a vault id in the path and body, a backpack id (a number) in the body, and a call that cannot resolve.
func TestRunAPICallsResolvesPlaceholders(t *testing.T) {
	var mu sync.Mutex
	var got []string
	view := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"backpack":[{"id":7,"code":"isc","name":"Scroll of Identify"},{"id":42,"code":"cap","name":"Cap of Fire"},{"id":43,"code":"cap","name":"Cap of Fire"}],"equipment":{"head":{"id":9,"code":"cap","name":"Cap of Fire"}}}`)
	}))
	defer view.Close()
	ans := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(b)))
		mu.Unlock()
		io.WriteString(w, `{"ok":true,"state":"queued"}`)
	}))
	defer ans.Close()
	calls := []scenario.APICall{
		{Path: "/api/vault/equip/{{vault.1.id}}", Method: "GET"},
		{Path: "/api/vault/equip", Body: map[string]any{"ids": []any{"{{vault.0.id}}"}, "slot": "auto"}},
		{Path: "/api/inventory/equip", Body: map[string]any{"id": "{{pack.item[code=cap,nth=1].id}}", "slot": "head"}},
		{Path: "/api/vault/equip", Body: map[string]any{"ids": []any{"{{vault.5.id}}"}}},
	}
	var log strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	reps := runAPICalls(ctx, ans.URL, view.URL, "tok", calls, []string{"v-aa", "v-bb"}, &log)
	want := []string{
		"GET /api/vault/equip/v-bb null",
		`POST /api/vault/equip {"ids":["v-aa"],"slot":"auto"}`,
		`POST /api/inventory/equip {"id":43,"slot":"head"}`,
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("sent\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(reps) != 4 || reps[3].Code != "template" || reps[3].Status != 0 || !strings.Contains(reps[3].Reason, "vault.5.id") {
		t.Fatalf("the unresolved call must record a template reply, got %+v", reps)
	}
	if !strings.Contains(string(reps[0].Body), `"state":"queued"`) {
		t.Fatalf("reply body not kept: %q", reps[0].Body)
	}
}

func TestMissingCaps(t *testing.T) {
	needs := []string{"item.create", "item.equip", "sandbox-d2d-binary", "input.select", "vault.paygold"}
	got := missingCaps(needs, []string{"item.create", "item.equip"})
	if len(got) != 1 || got[0] != "vault.paygold" {
		t.Fatalf("missing %v, want only vault.paygold (other needs are not d2d capabilities)", got)
	}
	if got := missingCaps(needs, nil); len(got) != 3 {
		t.Fatalf("a d2d without caps lacks %v", got)
	}
}

// A scenario that needs vault.paygold is an unmeasured run: real time with --vault-pay, no --lockstep (the fork refuses the
// payment under it); every other scenario keeps --lockstep and never gets --vault-pay.
func TestBotD2dArgsForTheGoldPayment(t *testing.T) {
	pay := botD2dArgs([]string{"item.decode", "vault.paygold"}, false)
	if slices.Contains(pay, "--lockstep") || !slices.Contains(pay, "--vault-pay") || !slices.Contains(pay, "--vault-verbs") {
		t.Fatalf("paygold scenario: %v", pay)
	}
	plain := botD2dArgs([]string{"item.full"}, true)
	if !slices.Contains(plain, "--lockstep") || slices.Contains(plain, "--vault-pay") || !slices.Contains(plain, "--vault-verbs") {
		t.Fatalf("plain scenario: %v", plain)
	}
}

func TestBotD2dArgsReadCombat(t *testing.T) {
	if got := strings.Join(botD2dArgs([]string{"read.minions"}, false), " "); got != "--lockstep --read-combat" {
		t.Errorf("a read need adds the flag: %q", got)
	}
	if got := strings.Join(botD2dArgs([]string{"item.full"}, false), " "); strings.Contains(got, "read-combat") {
		t.Errorf("no read need, no flag: %q", got)
	}
}

// A staged gear-tier run empties the pack first, ledgered, so the tier's gives find room (V: the first clone run was BLOCKED
// on `debug give ... pack: no room`).
func TestApplySeedsGearTierClearsThePackFirst(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		t.Run(class, func(t *testing.T) {
			dir := t.TempDir()
			g := &fakeGame{}
			s := seedScenario(class, scenario.Pre{GearTier: class + "/T24", FromSave: "clvl-24"}) // T24: no stat move (T10 and T18 of the Sorceress move Energy to Strength)
			su, err := scenario.BuildSetup(s, class, 11)
			if err != nil {
				t.Fatal(err)
			}
			ledger := filepath.Join(dir, "ledger.jsonl")
			if _, err := applySeeds(context.Background(), g, su, ledger, dir, chainStub, "h"); err != nil {
				t.Fatal(err)
			}
			if len(g.lines) == 0 || g.lines[0] != "debug clearinv" {
				t.Fatalf("first verb %v, want debug clearinv", g.lines)
			}
			lf, _ := os.ReadFile(ledger)
			if !strings.Contains(string(lf), "empty the pack") {
				t.Errorf("ledger lacks the clear reason:\n%s", lf)
			}
		})
	}
}

// A tier stat move writes the two attributes (ledgered verbs) and keeps the stat total, for two classes.
func TestMoveStatKeepsTotal(t *testing.T) {
	for _, tc := range []struct {
		class string
		attrs [4]int
	}{{"Sorceress", [4]int{10, 25, 71, 59}}, {"Paladin", [4]int{30, 20, 60, 15}}, {"Sorceress", [4]int{12, 25, 71, 59}}} {
		t.Run(fmt.Sprint(tc.class, tc.attrs[0]), func(t *testing.T) {
			g := &fakeGame{attrs: tc.attrs}
			sd := scenario.Seed{Kind: scenario.SeedStat, StatFrom: 1, StatTo: 0, Points: 12, Reason: "r"}
			do := func(line, _ string) error { _, err := g.Do(context.Background(), line); return err }
			if err := moveStat(context.Background(), g, do, sd); err != nil {
				t.Fatal(err)
			}
			want := tc.attrs
			if want[0] < 12 {
				want[3] -= 12 - want[0]
				want[0] = 12
			}
			if g.attrs != want {
				t.Fatalf("attrs %v want %v", g.attrs, want)
			}
			before := len(g.lines)
			if err := moveStat(context.Background(), g, do, sd); err != nil || len(g.lines) != before {
				t.Fatalf("a hero that has the minimum gets no write: %v, %d new lines", err, len(g.lines)-before)
			}
			sd.Points = 99
			if err := moveStat(context.Background(), g, do, sd); err == nil {
				t.Fatal("moving more points than the stat holds must fail")
			}
		})
	}
}

// Card vaultnowhere: tab_fill reads one real 1 by 1 item and stores copies of it, one per cell of Main and the plain tabs.
func TestApplySeedsTabFill(t *testing.T) {
	dir := t.TempDir()
	g := &fakeGame{}
	pre := scenario.Pre{Vault: &scenario.VaultSeed{TabFill: &scenario.TabFill{Code: "rin", Quality: 4, Count: scenario.TabFillMax}}}
	su, err := scenario.BuildSetup(seedScenario("Sorceress", pre), "Sorceress", 3)
	if err != nil {
		t.Fatal(err)
	}
	out, err := applySeeds(context.Background(), g, su, filepath.Join(dir, "l"), dir, chainStub, "PgTabs")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.VaultIDs) != 1 || len(g.items) != 0 {
		t.Fatalf("%d seed ids, hero carries %d; want 1, 0", len(out.VaultIDs), len(g.items))
	}
	if ok, fnd := vaultCheck(vault.HeroDir(filepath.Join(dir, "vaults"), "PgTabs")); !ok || len(fnd) != 0 {
		t.Fatalf("vault check of the filled tabs: checked %v, findings %v", ok, fnd)
	}
	st, err := vault.Open(vault.HeroDir(filepath.Join(dir, "vaults"), "PgTabs"), "PgTabs", vault.Options{NoSync: true, Tabs: func() bool { return true }})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, tab := range []string{"main", "t1", "t2", "t3"} {
		o, err := st.Occupancy(tab)
		if err != nil {
			t.Fatal(err)
		}
		if o.Used() != 96 {
			t.Errorf("tab %s used %d cells, want 96", tab, o.Used())
		}
	}
	if n := len(st.Dump()); n != scenario.TabFillMax {
		t.Errorf("%d live records, want %d", n, scenario.TabFillMax)
	}
}

func TestTabFillValidate(t *testing.T) {
	bad := []scenario.VaultSeed{
		{TabFill: &scenario.TabFill{Code: "cap", Count: 5}},
		{TabFill: &scenario.TabFill{Code: "rin", Count: 0}},
		{TabFill: &scenario.TabFill{Code: "rin", Count: scenario.TabFillMax + 1}},
	}
	for i, v := range bad {
		if v.Validate() == nil {
			t.Errorf("case %d validated", i)
		}
	}
	if err := (scenario.VaultSeed{TabFill: &scenario.TabFill{Code: "jew", Quality: 4, Count: 383}}).Validate(); err != nil {
		t.Error(err)
	}
}

// twoHandGame refuses a bow while both hands hold an item, like the fork's item verbs, and reports body slots.
type twoHandGame struct {
	fakeGame
	slot map[int]int // item id -> body slot while worn
}

func (g *twoHandGame) Do(ctx context.Context, line string) (*d2dctl.Reply, error) {
	f := strings.Fields(line)
	if len(f) == 4 && f[0] == "item" && f[1] == "equip" {
		id, _ := strconv.Atoi(f[2])
		sl, _ := strconv.Atoi(f[3])
		for _, it := range g.items {
			if it.id == id && it.code == "hbw" {
				held := 0
				for _, s := range g.slot {
					if s == 4 || s == 5 {
						held++
					}
				}
				if held == 2 {
					g.lines = append(g.lines, line)
					return nil, fmt.Errorf("d2d: twohand a second item would have to come off")
				}
			}
		}
		if _, err := g.fakeGame.Do(ctx, line); err != nil {
			return nil, err
		}
		for oid, s := range g.slot { // a worn item of the slot goes back to the pack
			if s == sl {
				delete(g.slot, oid)
			}
		}
		g.slot[id] = sl
		return &d2dctl.Reply{Rest: "ok"}, nil
	}
	if len(f) == 3 && f[0] == "item" && f[1] == "unequip" {
		id, _ := strconv.Atoi(f[2])
		delete(g.slot, id)
		for _, it := range g.items {
			if it.id == id {
				it.loc = 0
			}
		}
		g.lines = append(g.lines, line)
		return &d2dctl.Reply{Rest: "ok"}, nil
	}
	return g.fakeGame.Do(ctx, line)
}

func (g *twoHandGame) Items(ctx context.Context) ([]d2dctl.Item, *d2dctl.Reply, error) {
	out, r, err := g.fakeGame.Items(ctx)
	for i := range out {
		id, _ := strconv.Atoi(out[i].Attrs["id"])
		if s, ok := g.slot[id]; ok {
			out[i].Attrs["slot"] = strconv.Itoa(s)
			out[i].Attrs["loc"] = "1"
		}
	}
	return out, r, err
}

// An Amazon bow tier: the bow is refused while the start items hold both hands, the seeding takes the other hand off and
// wears the bow again; a Barbarian one-hander tier never needs it (card amazonfull).
func TestApplySeedsBowTakesTheOtherHandOff(t *testing.T) {
	for _, class := range []string{"Amazon", "Barbarian"} {
		t.Run(class, func(t *testing.T) {
			dir := t.TempDir()
			g := &twoHandGame{slot: map[int]int{1: 4, 2: 5}} // start Javelin (rhand) and Buckler (lhand)
			g.items = []*fakeItem{{id: 1, code: "jav", loc: 1}, {id: 2, code: "buc", loc: 1}}
			s := seedScenario(class, scenario.Pre{GearTier: class + "/T18", FromSave: "clvl-18"})
			su, err := scenario.BuildSetup(s, class, 11)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := applySeeds(context.Background(), g, su, filepath.Join(dir, "ledger.jsonl"), dir, chainStub, "h"); err != nil {
				t.Fatal(err)
			}
			unequips := 0
			for _, l := range g.lines {
				if strings.HasPrefix(l, "item unequip") {
					unequips++
				}
			}
			if class == "Amazon" && unequips != 1 || class == "Barbarian" && unequips != 0 {
				t.Errorf("%s: %d unequips, lines %v", class, unequips, g.lines)
			}
		})
	}
}

// TestCorpseSeedFileIsABotDeathRecord guards the mirror in internal/scenario/corpseseed.go against a rename in bot.DeathRecord.
func TestCorpseSeedFileIsABotDeathRecord(t *testing.T) {
	dir := t.TempDir()
	if err := (scenario.CorpseSeed{Value: 2500, X: 3, Y: 4}).Seed(dir, nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "deaths.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Records []json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(b, &f); err != nil || len(f.Records) != 1 {
		t.Fatalf("%v %d", err, len(f.Records))
	}
	dec := json.NewDecoder(strings.NewReader(string(f.Records[0])))
	dec.DisallowUnknownFields()
	var rec bot.DeathRecord
	if err := dec.Decode(&rec); err != nil {
		t.Fatal(err)
	}
	if rec.CorpseValue != 2500 || rec.Pos.X != 3 || rec.Retrieved || time.Since(rec.Time) > time.Hour {
		t.Fatalf("%+v", rec)
	}
}
