package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

func gearPlan(t *testing.T, class, tier string) *scenario.GearPlan {
	t.Helper()
	tr, label, err := scenario.ResolveGearTier(class+"/"+tier, class)
	if err != nil {
		t.Fatal(err)
	}
	return &scenario.GearPlan{Label: label, Tier: tr}
}

func wornItems(g *scenario.GearPlan) []d2dctl.Item {
	var out []d2dctl.Item
	for _, it := range g.Tier.Items {
		out = append(out, d2dctl.Item{Code: it.Code, Attrs: map[string]string{"loc": "1", "slot": itoa(scenario.BodySlot[it.Slot]), "q": itoa(max(it.Quality, 2))}})
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }

// The worn read compares slot and code with the table, for two classes; a displaced or missing piece is named.
func TestWornReadAgainstTier(t *testing.T) {
	for _, c := range []string{"Paladin", "Sorceress"} {
		g := gearPlan(t, c, "T18")
		items := wornItems(g)
		if _, d := readWornAgainst(g, items); len(d) != 0 {
			t.Fatalf("%s: faithful read differs: %v", c, d)
		}
		items[0].Code = "zzz"
		if _, d := readWornAgainst(g, items); len(d) != 1 || !strings.Contains(d[0], "zzz worn") {
			t.Errorf("%s: a different item in the slot: %v", c, d)
		}
		items[0].Attrs["loc"] = "0" // in the pack, not worn
		if _, d := readWornAgainst(g, items); len(d) != 1 || !strings.Contains(d[0], "nothing worn") {
			t.Errorf("%s: an item left in the pack: %v", c, d)
		}
	}
}

// At the end of the run a changed worn set is recorded (the sentence then says "started in"); not read claims nothing.
func TestCheckWornEnd(t *testing.T) {
	for _, c := range []string{"Paladin", "Sorceress"} {
		g := gearPlan(t, c, "T18")
		su := scenario.Setup{Gear: g}
		var res scenario.Result
		st := scenario.State{Has: []string{"items"}}
		st.Worn, _ = readWornAgainst(g, wornItems(g))
		checkWornEnd(&res, su, st)
		if res.WornEndOK == nil || !*res.WornEndOK || len(res.WornDiff) != 0 {
			t.Fatalf("%s: %+v", c, res)
		}
		st.Worn = st.Worn[1:] // the bot sold a piece
		res = scenario.Result{}
		checkWornEnd(&res, su, st)
		if res.WornEndOK == nil || *res.WornEndOK || len(res.WornDiff) != 1 {
			t.Errorf("%s: a sold piece: %+v", c, res)
		}
		res = scenario.Result{}
		checkWornEnd(&res, su, scenario.State{})
		if res.WornEndOK != nil {
			t.Errorf("%s: not read must claim nothing: %+v", c, res)
		}
		res = scenario.Result{}
		checkWornEnd(&res, scenario.Setup{}, st) // no tier: nothing recorded
		if res.WornEndOK != nil {
			t.Errorf("%s: no tier: %+v", c, res)
		}
	}
}

// F1: an accepted write is counted from the journal even when no refusal text exists.
func TestJournalCountsAcceptedItemAndPayWrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.jnl")
	body := "# journal\n" +
		">\t1\titem create aabb stash\tcreate id=1\tf:1\n" + // accepted: a write
		">\t2\titem equipdirect cc 4 identified=1\tok equipped 4\tf:2\n" + // accepted: a write
		">\t3\tdebug paygold 100 o-1\t{\"ok\":true}\tf:3\n" + // accepted: a write
		">\t4\titem equip 5 4\tok\tf:4\n" + // the game's own item action: not a write
		">\t5\titem create aabb stash\terr vault verbs off: item create needs d2d --vault-verbs\tf:5\n" + // refused
		">\t6\titem unequipdirect 4\terr:lab verbs off\tf:6\n" + // refused
		">\t7\titems\tabc\tf:7\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	v, ok := journalWriteVerbs(p)
	if !ok || len(v) != 3 {
		t.Fatalf("three accepted writes, got %v %v", v, ok)
	}
	// a restart row keeps the first leg's journal beside the second
	if err := os.WriteFile(p+".leg1", []byte(">\t1\tdebug give hp1 pack\tabc\tf:1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, _ := journalWriteVerbs(p); len(v) != 4 {
		t.Errorf("first leg not counted: %v", v)
	}
}

// The accepted writes reach the run's cheat ledger as successful entries after the marker: the d2cheat count and the
// Proving Ground count agree, and a refusal-only line (the old behaviour) cannot read 0 for an accepted write.
func TestRecordAcceptedMakesTheCountHonest(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 3, 3, 0, 0, 0, time.UTC)
	l, err := startRunLedger(filepath.Join(dir, "r.cheats.jsonl"), filepath.Join(dir, "none"), "r1", "pg-x", "Hero", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := recordAccepted(l, "r1", "pg-x", "Hero", []string{"item equipdirect cc 4", "debug paygold 5 o"}, now); err != nil {
		t.Fatal(err)
	}
	if n, err := endRunLedger(l, "r1", "pg-x", "Hero", 0, now); err != nil || n != 2 {
		t.Fatalf("two accepted writes, none refused: %d %v", n, err)
	}
	if n, _, _ := l.WritesAfterStart("r1"); n != 2 {
		t.Fatalf("d2cheat count %d", n)
	}
}
