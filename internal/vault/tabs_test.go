package vault

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/data"
)

// The store does not know classes; the tests still run two heroes (a Sorceress and a Paladin vault) the way the other
// vault tests do, so a per-hero leak would show.
var tabHeroes = []string{"sorceress", "paladin"}

func openTabs(t testing.TB, dir, hero string, on *bool) *Store {
	t.Helper()
	s, err := Open(dir, hero, Options{Now: fixed, NoSync: true, Capacity: func() int { return 3 }, Tabs: func() bool { return *on }})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func gem(i int) Item { // stackable: the type chain holds "gem"
	return Item{Raw: fmt.Sprintf("6765%04x", i), Code: "gxs", Name: "Chipped Sapphire", Chain: []string{"gems", "gem"}}
}

func grid(tab string, x, y, w, h int) At { return At{Tab: tab, X: x, Y: y, W: w, H: h} }

func TestTabsOffKeepsTheOldVault(t *testing.T) {
	off := false
	s := openTabs(t, t.TempDir(), "sorceress", &off)
	r, err := s.Add(mk(1, "wsp", 4, 10))
	must(t, err)
	if _, err := s.Add(mk(1, "wsp", 4, 10)); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("dedupe off: %v", err)
	}
	if err := s.Place(r.ID, grid(MainTab, 0, 0, 1, 3), 0); !errors.Is(err, ErrTabsOff) {
		t.Fatalf("place: %v", err)
	}
	if _, err := s.AddAt(mk(2, "wsp", 4, 10), &At{Tab: MainTab, W: 1, H: 1}, 0); !errors.Is(err, ErrTabsOff) {
		t.Fatalf("addat: %v", err)
	}
	if err := s.SetTab(Tab{ID: "t9", Kind: KindPlain}, "x"); !errors.Is(err, ErrTabsOff) {
		t.Fatalf("settab: %v", err)
	}
	if err := s.OrderTabs([]string{MainTab}, 0); !errors.Is(err, ErrTabsOff) {
		t.Fatalf("order: %v", err)
	}
	s.Add(mk(2, "wsp", 4, 10))
	s.Add(mk(3, "wsp", 4, 10))
	if _, err := s.Add(mk(4, "wsp", 4, 10)); !errors.Is(err, ErrFull) {
		t.Fatalf("capacity still applies: %v", err)
	}
	if tabs := s.Tabs(); len(tabs) != 4 || tabs[0].ID != MainTab || tabs[0].Cols != DefaultCols {
		t.Fatalf("starter view: %+v", tabs)
	}
	b, _ := os.ReadFile(filepath.Join(s.dir, LogFile))
	if strings.Contains(string(b), `"ev":"tab"`) || strings.Contains(string(b), `"at"`) || strings.Contains(string(b), `"unit"`) {
		t.Fatalf("tabs off wrote tab data:\n%s", b)
	}
}

func TestTabUnitRecordsPlaceStackMove(t *testing.T) {
	for _, hero := range tabHeroes {
		on := true
		s := openTabs(t, t.TempDir(), hero, &on)
		var ids []string
		for range 7 { // seven identical gems: seven unit records, no dedupe, no capacity (3) with tabs on
			r, err := s.Add(gem(1))
			must(t, err)
			ids = append(ids, r.ID)
		}
		if ids[1] != ids[0]+"~1" || ids[6] != ids[0]+"~6" {
			t.Fatalf("%s: unit ids %v", hero, ids)
		}
		if st := s.Status(); st.Count != 7 || !st.Tabs || st.Unplaced != 7 || st.Full || st.Over {
			t.Fatalf("%s: status %+v", hero, st)
		}
		at := grid(MainTab, 2, 3, 1, 1)
		for i := range StackDepth {
			must(t, s.Place(ids[i], at, 0))
		}
		if err := s.Place(ids[5], at, 0); PlaceKind(err) != PosStack {
			t.Fatalf("%s: sixth unit: %v", hero, err)
		}
		sword, err := s.AddAt(mk(9, "wsp", 4, 10), &At{Tab: MainTab, X: 0, Y: 0, W: 1, H: 3}, 0)
		must(t, err)
		if _, err := s.AddAt(mk(10, "wsp", 4, 10), &At{Tab: MainTab, X: 0, Y: 2, W: 2, H: 2}, 0); PlaceKind(err) != PosOverlap {
			t.Fatalf("%s: overlap: %v", hero, err)
		}
		if _, err := s.AddAt(mk(10, "wsp", 4, 10), &At{Tab: MainTab, X: 7, Y: 0, W: 2, H: 2}, 0); PlaceKind(err) != PosOutside {
			t.Fatalf("%s: outside: %v", hero, err)
		}
		if _, err := s.AddAt(mk(10, "wsp", 4, 10), &At{Tab: "t7", W: 1, H: 1}, 0); PlaceKind(err) != PosUnknownTab {
			t.Fatalf("%s: unknown tab: %v", hero, err)
		}
		// Same bytes but not stackable: a second sword cannot share the first one's cells.
		twin, err := s.Add(mk(9, "wsp", 4, 10))
		must(t, err)
		if err := s.Place(twin.ID, *sword.At, 0); PlaceKind(err) != PosStack {
			t.Fatalf("%s: sword stack: %v", hero, err)
		}
		// A batch is all or none: the first move fits, the second does not.
		ver := s.Version()
		if err := s.Move([]Move{{ID: sword.ID, At: grid("t1", 0, 0, 1, 3)}, {ID: ids[5], At: grid("t1", 0, 1, 1, 1)}}, ver); PlaceKind(err) != PosOverlap {
			t.Fatalf("%s: bad batch: %v", hero, err)
		}
		if r, _ := s.Get(sword.ID); r.At == nil || r.At.Tab != MainTab || s.Version() != ver {
			t.Fatalf("%s: a refused batch changed something: %+v", hero, r.At)
		}
		// Swap two places in one batch: the stack's cell to the sword's top cell is not free until the sword leaves.
		must(t, s.Move([]Move{{ID: sword.ID, At: grid(MainTab, 2, 4, 1, 3)}, {ID: twin.ID, At: grid(MainTab, 0, 0, 1, 3)}}, ver))
		if err := s.Place(ids[5], grid("t2", 0, 0, 1, 1), ver); !errors.Is(err, ErrStale) {
			t.Fatalf("%s: stale: %v", hero, err)
		}
		// A final state frees the cell.
		must(t, s.Discard(twin.ID, "junk"))
		if o, _ := s.Occupancy(MainTab); !o.Free(0, 0, 1, 3) || o.Used() != 1+3 {
			t.Fatalf("%s: after discard: used %d %+v", hero, o.Used(), o.Items)
		}
		if got, _ := s.Query(Filter{Tab: ShelfTab}); len(got) != 2 { // ids[5], ids[6]
			t.Fatalf("%s: shelf %d", hero, len(got))
		}
		if got, _ := s.Query(Filter{Tab: MainTab}); len(got) != StackDepth+1 {
			t.Fatalf("%s: main %d", hero, len(got))
		}
		checkOcc(t, s)
		before := occAll(t, s)
		must(t, s.Close())
		for _, snap := range []bool{true, false} {
			if !snap {
				os.Remove(filepath.Join(s.dir, IndexFile))
			}
			s2 := openTabs(t, s.dir, hero, &on)
			if got := occAll(t, s2); !reflect.DeepEqual(got, before) {
				t.Fatalf("%s snapshot=%v: reopen differs:\n%v\n%v", hero, snap, got, before)
			}
			if st := s2.Status(); st.Anomalies != 0 || st.Misplaced != 0 {
				t.Fatalf("%s: reopen status %+v", hero, st)
			}
			s2.Close()
		}
	}
}

func TestTabEventsAndCurrencySlots(t *testing.T) {
	on := true
	dir := t.TempDir()
	s := openTabs(t, dir, "paladin", &on)
	must(t, s.SetTab(Tab{ID: "gems", Kind: KindGems, Name: "Gems", CapTier: 1}, "order shop-1"))
	must(t, s.SetTab(Tab{ID: "t1", Kind: KindAffinity, AffTier: 1, Aff: json.RawMessage(`{"v":1,"cells":{"rare":["rare"]}}`)}, "order shop-2"))
	if err := s.SetTab(Tab{ID: "t1", Kind: KindGems}, "x"); !errors.Is(err, ErrTab) {
		t.Fatalf("kind change: %v", err)
	}
	if err := s.SetTab(Tab{ID: "t2", Kind: KindPlain, Cols: 10, Rows: 10}, "x"); !errors.Is(err, ErrTab) {
		t.Fatalf("geometry change: %v", err)
	}
	if err := s.SetTab(Tab{ID: "main2", Kind: KindMain}, "x"); !errors.Is(err, ErrTab) {
		t.Fatalf("second main: %v", err)
	}
	for i := range 8 { // a currency slot has no depth of its own (the cap is the placer's)
		r, err := s.Add(gem(1))
		must(t, err)
		must(t, s.Place(r.ID, At{Tab: "gems", Slot: "gxs"}, 0))
		_ = i
	}
	r, _ := s.Add(gem(2))
	if err := s.Place(r.ID, At{Tab: "gems", Slot: "gxt"}, 0); PlaceKind(err) != PosSlot {
		t.Fatalf("slot of another kind: %v", err)
	}
	must(t, s.OrderTabs([]string{"gems", "t1", MainTab, "t2", "t3"}, 0))
	if err := s.OrderTabs([]string{"gems", MainTab}, 0); !errors.Is(err, ErrTab) {
		t.Fatalf("partial order: %v", err)
	}
	tabs := s.Tabs()
	if tabs[0].ID != "gems" || tabs[0].Order != 0 || tabs[2].ID != MainTab || tabs[1].Kind != KindAffinity || string(tabs[1].Aff) == "" {
		t.Fatalf("tabs: %+v", tabs)
	}
	o, err := s.Occupancy("gems")
	if err != nil || len(o.Items) != 8 || o.Used() != 8 {
		t.Fatalf("gems: %+v %v", o, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, LogFile))
	if !bytes.Contains(b, []byte(`"at":{"tab":"gems","slot":"gxs"}`)) || !bytes.Contains(b, []byte(`"ev":"tabs","t"`)) {
		t.Fatalf("log lines:\n%s", b)
	}
	s.Close()
	s = openTabs(t, dir, "paladin", &on)
	if got := s.Tabs(); !reflect.DeepEqual(got, tabs) {
		t.Fatalf("tabs after reopen:\n%#v\n%#v", got, tabs)
	}
	s.Close()
}

func TestFootprintFromGameTable(t *testing.T) {
	on := true
	s, err := Open(t.TempDir(), "sorceress", Options{Now: fixed, NoSync: true, Tabs: func() bool { return on },
		Footprint: DataFootprint(fakeSizer{"wsp": {1, 3}})})
	must(t, err)
	if _, err := s.AddAt(mk(1, "wsp", 4, 10), &At{Tab: MainTab, W: 2, H: 2}, 0); PlaceKind(err) != PosOutside {
		t.Fatalf("wrong footprint accepted: %v", err)
	}
	if _, err := s.AddAt(mk(1, "wsp", 4, 10), &At{Tab: MainTab, W: 1, H: 3}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddAt(mk(2, "xyz", 4, 10), &At{Tab: MainTab, X: 3, W: 2, H: 2}, 0); err != nil { // not in the table: trusted
		t.Fatal(err)
	}
}

type fakeSizer map[string][2]int

func (f fakeSizer) ItemByCode(code string) *data.ItemBase {
	if wh, ok := f[code]; ok {
		return &data.ItemBase{Code: code, Width: wh[0], Height: wh[1]}
	}
	return nil
}

// A log written before tabs (the fixture is a real-format v1 log: adds, a pin, a keep queue, a sale queue, a kept record,
// a missed drop) opens with tabs on as the shelf: same live count, same ids, pins and queues intact, nothing placed.
func TestOldLogBecomesTheShelf(t *testing.T) {
	for _, hero := range tabHeroes {
		dir := t.TempDir()
		raw, err := os.ReadFile("testdata/oldlog-v1.jsonl")
		must(t, err)
		must(t, os.WriteFile(filepath.Join(dir, LogFile), raw, 0o644))
		off := false
		old := openTabs(t, dir, hero, &off)
		want := old.Dump()
		old.Close()
		os.Remove(filepath.Join(dir, IndexFile))

		on := true
		s := openTabs(t, dir, hero, &on)
		got := s.Dump()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: records differ with tabs on:\n%+v\n%+v", hero, got, want)
		}
		st := s.Status()
		if st.Anomalies != 0 || st.Unplaced != st.Count || st.Count != 4 || st.Pins != 1 {
			t.Fatalf("%s: status %+v", hero, st)
		}
		if len(s.KeepQueued()) != 1 || len(s.SellQueued()) != 1 || s.MissedDrops().Count != 1 {
			t.Fatalf("%s: queues lost", hero)
		}
		// The shelf only gives: a shelf record moves into a tab, and the old records keep their ids.
		shelf := s.Unplaced()
		must(t, s.Place(shelf[0].ID, grid(MainTab, 0, 0, 1, 3), 0))
		if r, _ := s.Get(shelf[0].ID); r.At == nil || r.Pin != shelf[0].Pin || r.State != shelf[0].State {
			t.Fatalf("%s: placed record changed: %+v", hero, r)
		}
		s.Close()
	}
}

// TestWriteOldLogFixture regenerates testdata/oldlog-v1.jsonl with tabs off (the code path that writes exactly the v1
// format); run with VAULT_WRITE_FIXTURE=1 only when the old format itself is meant to change (it is not).
func TestWriteOldLogFixture(t *testing.T) {
	if os.Getenv("VAULT_WRITE_FIXTURE") == "" {
		t.Skip("fixture is committed")
	}
	dir := t.TempDir()
	c := &clock{}
	s, err := Open(dir, "fixture", Options{Now: c.now, NoSync: true, Capacity: func() int { return 10 }})
	must(t, err)
	a, _ := s.Add(mk(1, "wsp", 4, 10))
	b, _ := s.Add(mk(2, "cap", 2, 5))
	d, _ := s.Add(mk(3, "rin", 6, 20))
	e, _ := s.Add(mk(4, "amu", 4, 15))
	f, _ := s.Add(mk(5, "lsd", 2, 3))
	must(t, s.Pin(a.ID))
	must(t, s.Keep(b.ID))
	must(t, s.OrderSell(d.ID))
	must(t, s.Keep(f.ID))
	must(t, s.BeginKeep(f.ID))
	must(t, s.CompleteKeep(f.ID))
	must(t, s.Miss(mk(6, "spr", 4, 9)))
	_ = e
	s.Close()
	raw, _ := os.ReadFile(filepath.Join(dir, LogFile))
	must(t, os.WriteFile("testdata/oldlog-v1.jsonl", raw, 0o644))
}

// legacyReplay is the reader of the binary before tabs, reduced to what decides which records it sees and in which
// state: its event struct (no position fields: Go's decoder ignores the new ones), its list of known events (anything
// else is a skipped anomaly), its dedupe (an add of bytes that are live is refused) and its state moves.
func legacyReplay(t *testing.T, path string) (live map[string]State, anomalies int) {
	t.Helper()
	type legacyEvent struct {
		Seq    int64  `json:"seq"`
		Ev     string `json:"ev"`
		ID     string `json:"id,omitempty"`
		Item   *Item  `json:"item,omitempty"`
		Trim   string `json:"trim,omitempty"`
		Reason string `json:"reason,omitempty"`
		N      int    `json:"n,omitempty"`
	}
	fh, err := os.Open(path)
	must(t, err)
	defer fh.Close()
	live = map[string]State{}
	hashOfID := map[string]string{}
	liveHash := map[string]bool{}
	end := func(id string) {
		delete(liveHash, hashOfID[id])
		delete(live, id)
	}
	known := map[string]State{"keepq": KeepQ, "keepfail": Recorded, "keepcancel": Recorded, "sellq": SellQ, "sellfail": Recorded, "sellcancel": Recorded}
	same := []string{"pin", "unpin", "kbegin", "kretry", "revq", "revcancel", "rstage", "rfail", "unseal", "seal", "props", "reseal", "sellord", "hold", "release"}
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		var ev legacyEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			anomalies++
			continue
		}
		switch {
		case ev.Ev == "add":
			h := hashOf(ev.Item.Raw)
			if liveHash[h] {
				anomalies++
				continue
			}
			if ev.Trim != "" {
				end(ev.Trim)
			}
			live[ev.ID], hashOfID[ev.ID], liveHash[h] = Recorded, h, true
		case ev.Ev == "miss" || ev.Ev == "missclear":
		case ev.Ev == "kept" || ev.Ev == "sold" || ev.Ev == "soldnow" || ev.Ev == "discard":
			if _, ok := live[ev.ID]; !ok {
				anomalies++
				continue
			}
			end(ev.ID)
		case ev.Ev == "reveal":
			if _, ok := live[ev.ID]; !ok {
				anomalies++
				continue
			}
			delete(liveHash, hashOfID[ev.ID])
			hashOfID[ev.ID] = hashOf(ev.Item.Raw)
			liveHash[hashOfID[ev.ID]] = true
		case known[ev.Ev] != "":
			if _, ok := live[ev.ID]; !ok {
				anomalies++
				continue
			}
			live[ev.ID] = known[ev.Ev]
		case slices.Contains(same, ev.Ev):
			if _, ok := live[ev.ID]; !ok {
				anomalies++
			}
		default:
			anomalies++
		}
	}
	return live, anomalies
}

// A log written with tabs on, read by the old reader: every record it sees is live in the new store in the same state;
// it sees exactly one record per live content (the unit records of a stack collapse to the first, as its dedupe did);
// the move, tab and tabs lines and the units are skipped, never misread.
func TestNewLogReadByTheOldReader(t *testing.T) {
	for _, hero := range tabHeroes {
		on := true
		dir := t.TempDir()
		s := openTabs(t, dir, hero, &on)
		var gems []string
		for range 4 {
			r, err := s.Add(gem(7))
			must(t, err)
			gems = append(gems, r.ID)
			must(t, s.Place(r.ID, grid("t1", 0, 0, 1, 1), 0))
		}
		sw, err := s.AddAt(mk(1, "wsp", 4, 10), &At{Tab: MainTab, W: 1, H: 3}, 0)
		must(t, err)
		ring, err := s.Add(mk(2, "rin", 6, 20))
		must(t, err)
		must(t, s.Move([]Move{{ID: sw.ID, At: grid("t2", 3, 3, 1, 3)}}, 0))
		must(t, s.Pin(ring.ID))
		must(t, s.Keep(gems[2]))
		must(t, s.OrderSell(sw.ID))
		must(t, s.SetTab(Tab{ID: "t2", Kind: KindPlain, Name: "Spare"}, "rename"))
		must(t, s.OrderTabs([]string{"t2", MainTab, "t1", "t3"}, 0))
		must(t, s.Discard(gems[0], "junk")) // the first unit leaves: the old reader now has no live gem
		newLive := map[string]State{}
		for _, r := range s.Dump() {
			if r.State.Live() {
				newLive[r.ID] = r.State
			}
		}
		s.Close()

		old, anomalies := legacyReplay(t, filepath.Join(dir, LogFile))
		for id, st := range old {
			if newLive[id] != st {
				t.Fatalf("%s: old reader sees %s as %s, the store has %q", hero, id, st, newLive[id])
			}
		}
		if len(old) != 2 || old[sw.ID] != SellQ || old[ring.ID] != Recorded {
			t.Fatalf("%s: old reader view %v (new %v)", hero, old, newLive)
		}
		if anomalies == 0 {
			t.Fatalf("%s: the new lines were not skipped", hero)
		}
		// What the old binary writes back (a plain add) reads as a shelf record in the new binary.
		f, _ := os.OpenFile(filepath.Join(dir, LogFile), os.O_APPEND|os.O_WRONLY, 0)
		it := mk(3, "cap", 2, 5)
		it.ID, it.Hero = "v-"+hashOf(it.Raw), hero
		line, _ := json.Marshal(map[string]any{"seq": 999, "ev": "add", "id": it.ID, "t": t0, "item": it})
		f.Write(append(line, '\n'))
		f.Close()
		s = openTabs(t, dir, hero, &on)
		if r, ok := s.Get(it.ID); !ok || r.At != nil || !r.State.Live() {
			t.Fatalf("%s: old binary's add: %+v %v", hero, r, ok)
		}
		if st := s.Status(); st.Anomalies != 0 || st.Count != len(newLive)+1 {
			t.Fatalf("%s: %+v", hero, st)
		}
		s.Close()
	}
}

// Bad positions in a log (hand edits, a changed grid, an older writer) degrade to the shelf: the LATER record becomes
// unplaced and a finding names why; nothing is lost and the same log always gives the same result.
func TestReplayBadPositionsGoToTheShelf(t *testing.T) {
	dir := t.TempDir()
	tab := func(id, kind string) string {
		return fmt.Sprintf(`{"seq":0,"ev":"tab","t":"2026-11-28T00:00:00Z","tab":{"id":%q,"kind":%q,"name":"","order":0,"aff":null,"afftier":0,"captier":0,"cols":8,"rows":12}}`, id, kind)
	}
	add := func(i int, it Item, at string) string {
		it.ID, it.Hero = fmt.Sprintf("v-x%d", i), "sorceress"
		b, _ := json.Marshal(it)
		l := fmt.Sprintf(`{"seq":%d,"ev":"add","id":%q,"t":"2026-11-28T00:00:00Z","item":%s`, i, it.ID, b)
		if at != "" {
			l += `,"at":` + at
		}
		return l + `,"unit":true}`
	}
	lines := []string{
		tab("main", "main"),
		add(1, mk(1, "wsp", 4, 10), `{"tab":"main","x":0,"y":0,"w":2,"h":3}`),
		add(2, mk(2, "wsp", 4, 10), `{"tab":"main","x":1,"y":1,"w":2,"h":2}`),  // overlaps 1
		add(3, mk(3, "wsp", 4, 10), `{"tab":"main","x":7,"y":11,"w":2,"h":2}`), // outside
		add(4, gem(1), `{"tab":"main","x":5,"y":5,"w":1,"h":1}`),
		add(5, gem(2), `{"tab":"main","x":5,"y":5,"w":1,"h":1}`),            // a stack of another content
		add(6, mk(6, "wsp", 4, 10), `{"tab":"t9","x":0,"y":0,"w":1,"h":1}`), // unknown tab
		add(7, gem(1), `{"tab":"main","x":5,"y":5,"w":1,"h":1}`),            // a good stack
		`{"seq":8,"ev":"move","t":"2026-11-28T00:00:00Z","moves":[{"id":"v-x7","at":{"tab":"main","x":0,"y":0,"w":1,"h":1}}]}`,
		add(1, mk(9, "wsp", 4, 10), ""), // reuses the id v-x1
	}
	must(t, os.WriteFile(filepath.Join(dir, LogFile), []byte(strings.Join(lines, "\n")+"\n"), 0o644))
	fnd, err := InspectFindings(dir)
	must(t, err)
	var kinds []string
	for _, f := range fnd {
		kinds = append(kinds, f.Kind+":"+f.ID)
	}
	want := []string{"overlap:v-x2", "outside:v-x3", "stack:v-x5", "unknown-tab:v-x6", "move:", "idclash:v-x1"}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("findings %v, want %v", kinds, want)
	}
	for range 2 { // same result twice (deterministic) and once more through the snapshot
		on := true
		s := openTabs(t, dir, "sorceress", &on)
		st := s.Status()
		if st.Count != 7 || st.Misplaced != 4 || st.Unplaced != 4 || st.Anomalies != 2 {
			t.Fatalf("status %+v", st)
		}
		if r, _ := s.Get("v-x7"); r.At == nil || r.At.X != 5 {
			t.Fatalf("the refused move moved v-x7: %+v", r.At)
		}
		checkOcc(t, s)
		s.Close()
	}
}

// A crash in the middle of a tab line (torn tail) loses that line only: the batch is all or none.
func TestTornTabLines(t *testing.T) {
	for _, step := range []string{"move", "add", "tab", "starter"} {
		on := true
		dir := t.TempDir()
		s := openTabs(t, dir, "sorceress", &on)
		var a, b *Rec
		if step != "starter" {
			var err error
			a, err = s.AddAt(mk(1, "wsp", 4, 10), &At{Tab: MainTab, W: 1, H: 3}, 0)
			must(t, err)
			b, err = s.AddAt(mk(2, "wsp", 4, 10), &At{Tab: MainTab, X: 1, W: 1, H: 3}, 0)
			must(t, err)
		}
		before := occAll(t, s)
		cut := func(line []byte) ([]byte, error) { return line[:len(line)/2], errors.New("power cut") }
		s.hook = cut
		var err error
		switch step {
		case "move":
			err = s.Move([]Move{{ID: a.ID, At: grid(MainTab, 1, 0, 1, 3)}, {ID: b.ID, At: grid(MainTab, 0, 0, 1, 3)}}, 0)
		case "add":
			_, err = s.AddAt(mk(3, "wsp", 4, 10), &At{Tab: MainTab, X: 2, W: 1, H: 3}, 0)
		case "tab":
			err = s.SetTab(Tab{ID: "t4", Kind: KindPlain}, "order o-1")
		case "starter":
			_, err = s.AddAt(mk(3, "wsp", 4, 10), &At{Tab: MainTab, X: 2, W: 1, H: 3}, 0)
		}
		if err == nil {
			t.Fatalf("%s: the cut did not fail", step)
		}
		s.f.Close()
		s2 := openTabs(t, dir, "sorceress", &on)
		if st := s2.Status(); !st.Repaired || st.Anomalies != 0 || st.Misplaced != 0 {
			t.Fatalf("%s: %+v", step, st)
		}
		if got := occAll(t, s2); !reflect.DeepEqual(got, before) {
			t.Fatalf("%s: torn line changed positions:\n%v\n%v", step, got, before)
		}
		if step == "starter" && len(s2.Tabs()) != 4 {
			t.Fatalf("starter tabs after a torn batch: %+v", s2.Tabs())
		}
		s2.Close()
	}
}

// Property: whatever the random sequence of adds, placements, moves, reveals and removals, no two units overlap, every
// unit is inside its grid, a stack is one content of at most StackDepth stackable units, and the replay (with and without
// the snapshot) gives the same occupancy.
func TestOccupancyNeverOverlaps(t *testing.T) {
	placed := 0
	for seed := int64(1); seed <= 40; seed++ {
		hero := tabHeroes[seed%2]
		rng := rand.New(rand.NewSource(seed))
		on := true
		dir := t.TempDir()
		s := openTabs(t, dir, hero, &on)
		tabs := []string{MainTab, "t1", "t2", "t3", "t9"}
		randAt := func() At {
			w, h := 1+rng.Intn(3), 1+rng.Intn(4)
			return grid(tabs[rng.Intn(len(tabs))], rng.Intn(9)-1+0, rng.Intn(13), w, h)
		}
		var ids []string
		for op := 0; op < 300; op++ {
			switch k := rng.Intn(10); {
			case k < 3:
				it := mk(rng.Intn(40), "wsp", 4, 10)
				if rng.Intn(2) == 0 {
					it = gem(rng.Intn(3))
				}
				at := randAt()
				if it.Code == "gxs" {
					at.W, at.H = 1, 1
				}
				if r, err := s.AddAt(it, &at, 0); err == nil {
					ids = append(ids, r.ID)
				} else if PlaceKind(err) == "" {
					t.Fatalf("seed %d: add: %v", seed, err)
				}
			case k < 4:
				if r, err := s.Add(gem(rng.Intn(3))); err == nil {
					ids = append(ids, r.ID)
				}
			case k < 7 && len(ids) > 0:
				var mv []Move
				for range 1 + rng.Intn(3) {
					id := ids[rng.Intn(len(ids))]
					at := randAt()
					if r, _ := s.Get(id); r.Code == "gxs" {
						at.W, at.H = 1, 1
					}
					mv = append(mv, Move{ID: id, At: at})
				}
				if err := s.Move(mv, 0); err != nil && PlaceKind(err) == "" && !errors.Is(err, ErrState) {
					t.Fatalf("seed %d: move: %v", seed, err)
				}
			case k < 8 && len(ids) > 0:
				id := ids[rng.Intn(len(ids))]
				if r, _ := s.Get(id); r.Code == "wsp" && !r.Identified {
					it := r.Item
					it.Raw += "ff"
					s.Reveal(id, it)
				}
			case len(ids) > 0:
				s.Discard(ids[rng.Intn(len(ids))], "x")
			}
			checkOcc(t, s)
		}
		before := occAll(t, s)
		must(t, s.Close())
		for _, snap := range []bool{true, false} {
			if !snap {
				os.Remove(filepath.Join(dir, IndexFile))
			}
			s2 := openTabs(t, dir, hero, &on)
			if got := occAll(t, s2); !reflect.DeepEqual(got, before) {
				t.Fatalf("seed %d snapshot=%v: replay differs", seed, snap)
			}
			if st := s2.Status(); st.Misplaced != 0 || st.Anomalies != 0 {
				t.Fatalf("seed %d: replay of a live-written log: %+v", seed, st)
			}
			checkOcc(t, s2)
			s2.Close()
		}
		for _, items := range before {
			placed += len(items)
		}
	}
	if placed < 400 { // the random walk must actually fill tabs, or the property says nothing
		t.Fatalf("only %d units placed over all seeds", placed)
	}
}

// checkOcc verifies the invariants from the records alone (not from the index under test).
func checkOcc(t *testing.T, s *Store) {
	t.Helper()
	tabs := map[string]Tab{}
	for _, tb := range s.Tabs() {
		tabs[tb.ID] = tb
	}
	type cell struct {
		tab  string
		x, y int
	}
	owner := map[cell][]Rec{}
	for _, r := range s.Dump() {
		if r.At == nil {
			continue
		}
		if !r.State.Live() {
			t.Fatalf("%s is %s and still holds %s", r.ID, r.State, r.At)
		}
		tb, ok := tabs[r.At.Tab]
		if !ok {
			t.Fatalf("%s in unknown tab %s", r.ID, r.At.Tab)
		}
		if !tb.Grid() {
			if r.At.Slot != r.Code {
				t.Fatalf("%s in slot %s", r.ID, r.At.Slot)
			}
			continue
		}
		a := r.At
		if a.X < 0 || a.Y < 0 || a.W < 1 || a.H < 1 || a.X+a.W > tb.Cols || a.Y+a.H > tb.Rows {
			t.Fatalf("%s outside: %s", r.ID, a)
		}
		for y := a.Y; y < a.Y+a.H; y++ {
			for x := a.X; x < a.X+a.W; x++ {
				owner[cell{a.Tab, x, y}] = append(owner[cell{a.Tab, x, y}], r)
			}
		}
	}
	s.mu.Lock() // the index the store decides with must say the same as the records
	n := 0
	for _, o := range s.occ {
		n += len(o.cells)
	}
	for c, rs := range owner {
		g := s.occ[c.tab].cells[c.y*tabs[c.tab].Cols+c.x]
		if g == nil || len(g.units) != len(rs) {
			s.mu.Unlock()
			t.Fatalf("index disagrees at %v: %+v vs %d records", c, g, len(rs))
		}
	}
	s.mu.Unlock()
	if n != len(owner) {
		t.Fatalf("index covers %d cells, records %d", n, len(owner))
	}
	for c, rs := range owner {
		if len(rs) == 1 {
			continue
		}
		if len(rs) > StackDepth {
			t.Fatalf("cell %v holds %d", c, len(rs))
		}
		for _, r := range rs[1:] {
			if *r.At != *rs[0].At || r.Hash != rs[0].Hash || !slices.Contains(r.Chain, "gem") {
				t.Fatalf("cell %v overlap: %s %s and %s %s", c, rs[0].ID, rs[0].At, r.ID, r.At)
			}
		}
	}
}

func occAll(t *testing.T, s *Store) map[string][]Placed {
	t.Helper()
	out := map[string][]Placed{}
	for _, tb := range s.Tabs() {
		o, err := s.Occupancy(tb.ID)
		must(t, err)
		out[tb.ID] = o.Items
	}
	return out
}

func TestExportV2RoundTrip(t *testing.T) {
	on, off := true, false
	src := openTabs(t, t.TempDir(), "sorceress", &on)
	must(t, src.SetTab(Tab{ID: "t4", Kind: KindPlain}, "order o-1"))
	_, err := src.AddAt(mk(1, "wsp", 4, 10), &At{Tab: "t4", X: 2, Y: 2, W: 1, H: 3}, 0)
	must(t, err)
	for range 3 {
		r, _ := src.Add(gem(1))
		must(t, src.Place(r.ID, grid(MainTab, 0, 0, 1, 1), 0))
	}
	src.Add(mk(2, "rin", 6, 20)) // on the shelf
	var buf bytes.Buffer
	must(t, src.Export(&buf))
	var ef exportFile
	must(t, json.Unmarshal(buf.Bytes(), &ef))
	if ef.Version != ExportVersionTabs || len(ef.Tabs) != 5 || len(ef.Items) != 5 {
		t.Fatalf("export: v%d %d tabs %d items", ef.Version, len(ef.Tabs), len(ef.Items))
	}

	dst := openTabs(t, t.TempDir(), "paladin", &on) // no t4 here: that item goes to the shelf
	res, err := dst.Import(bytes.NewReader(buf.Bytes()))
	if err != nil || res.Added != 5 || res.Unplaced != 1 {
		t.Fatalf("import v2: %+v %v", res, err)
	}
	if o, _ := dst.Occupancy(MainTab); len(o.Items) != 3 {
		t.Fatalf("stack not kept: %+v", o.Items)
	}
	if res, _ := dst.Import(bytes.NewReader(buf.Bytes())); res.Duplicate != 5 || res.Added != 0 {
		t.Fatalf("re-import: %+v", res) // every copy, the three gem units included, is held already
	}

	old := openTabs(t, t.TempDir(), "paladin", &off) // a tabs-off vault reads a v2 file and ignores positions
	res, err = old.Import(bytes.NewReader(buf.Bytes()))
	if err != nil || res.Added != 3 || res.Blocked != 0 || res.Duplicate != 2 {
		t.Fatalf("import v2 into tabs off: %+v %v", res, err)
	}
	buf.Reset()
	must(t, old.Export(&buf))
	if !strings.HasPrefix(buf.String(), `{"version":1,`) || strings.Contains(buf.String(), `"at"`) {
		t.Fatalf("tabs-off export is not v1: %s", buf.String())
	}
}

// A revealed unit of a stack has new bytes: it cannot stay in the stack and goes to the shelf.
func TestRevealLeavesTheStack(t *testing.T) {
	on := true
	s := openTabs(t, t.TempDir(), "paladin", &on)
	var ids []string
	for range 2 {
		r, _ := s.Add(gem(1))
		must(t, s.Place(r.ID, grid(MainTab, 0, 0, 1, 1), 0))
		ids = append(ids, r.ID)
	}
	it := gem(9)
	must(t, s.Reveal(ids[1], it))
	if r, _ := s.Get(ids[1]); r.At != nil {
		t.Fatalf("revealed unit kept its stack place: %s", r.At)
	}
	checkOcc(t, s)
}
