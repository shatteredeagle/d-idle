package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

func ip(n int) *int { return &n }

// withOpenerRows installs rows for one test and restores the shipped ones.
func withOpenerRows(t *testing.T, rows []OpenerRow) {
	t.Helper()
	loadOpenerRows()
	old := openerRows
	openerRows = rows
	t.Cleanup(func() { openerRows = old })
}

func sorcHero() *d2.Player {
	return &d2.Player{Skills: []d2.Skill{{ID: 36, Level: 5}, {ID: 42, Level: 1}}, Mana: 200, MaxMana: 200}
}

// The opener parameters (casts, stop life percent, range) are data per class and boss row; a row field left out keeps
// the knob and the skill range of today. The row is read by class and boss key, never by a literal in fight.go.
func TestOpenerRowOverridesCastsStopAndRange(t *testing.T) {
	h := newHarness(t)
	tg := Target{Boss: true, Elite: true, Dist: 4, LifePct: 100, Mon: &data.Monster{Key: "andariel"}}
	hero := sorcHero()
	// today: range of a level 1 Static Field is 3, so distance 4 is out of reach
	if _, ok := h.f.staticOpener(hero, &tg, &track{}); ok {
		t.Fatal("opener fired out of the skill range with no row")
	}
	withOpenerRows(t, []OpenerRow{{Class: "sorceress", Boss: "andariel", Casts: ip(8), StopLifePct: map[string]int{"normal": 40}, Range: ip(4)}})
	if _, ok := h.f.staticOpener(hero, &tg, &track{}); !ok {
		t.Fatal("row range 4 did not reach a boss at distance 4")
	}
	if _, ok := h.f.staticOpener(hero, &tg, &track{statics: 7}); !ok {
		t.Fatal("row casts 8 stopped at 7")
	}
	if _, ok := h.f.staticOpener(hero, &tg, &track{statics: 8}); ok {
		t.Fatal("row casts 8 allowed a ninth cast")
	}
	low := tg
	low.LifePct = 40
	if _, ok := h.f.staticOpener(hero, &low, &track{}); ok {
		t.Fatal("stop line 40 still cast at 40 percent")
	}
	mid := tg
	mid.LifePct = 41
	if _, ok := h.f.staticOpener(hero, &mid, &track{}); !ok {
		t.Fatal("stop line 40 stopped at 41 percent")
	}
	// another boss and the Paladin are untouched by the Andariel row
	other := tg
	other.Mon = &data.Monster{Key: "duriel"}
	if _, ok := h.f.staticOpener(hero, &other, &track{}); ok {
		t.Fatal("andariel row applied to another boss (range 4)")
	}
}

func TestOpenerRowNeverTouchesAnotherClass(t *testing.T) {
	h := newHarness(t)
	withOpenerRows(t, []OpenerRow{{Class: "paladin", Casts: ip(0)}})
	tg := Target{Boss: true, Elite: true, Dist: 3, LifePct: 100, Mon: &data.Monster{Key: "andariel"}}
	if _, ok := h.f.staticOpener(sorcHero(), &tg, &track{}); !ok {
		t.Fatal("a paladin row switched the sorceress opener off")
	}
	withOpenerRows(t, []OpenerRow{{Class: "sorceress", Casts: ip(0)}})
	if _, ok := h.f.staticOpener(sorcHero(), &tg, &track{}); ok {
		t.Fatal("a sorceress row with casts 0 did not switch the opener off")
	}
}

func TestOpenerRowsRejectUnknownClassAndDifficulty(t *testing.T) {
	profiles := []Profile{{Class: "sorceress"}, {Class: "paladin"}}
	if _, err := parseOpenerRows([]byte(`{"rows":[{"class":"wizard","casts":8}]}`), profiles); err == nil || !strings.Contains(err.Error(), "wizard") {
		t.Fatalf("unknown class error = %v, want it to name wizard", err)
	}
	if _, err := parseOpenerRows([]byte(`{"rows":[{"class":"sorceress","stopLifePct":{"easy":40}}]}`), profiles); err == nil || !strings.Contains(err.Error(), "easy") {
		t.Fatalf("unknown difficulty error = %v, want it to name easy", err)
	}
	if _, err := parseOpenerRows([]byte(`{"rows":[{"class":"sorceress","casts":-1}]}`), profiles); err == nil {
		t.Fatal("negative casts accepted")
	}
	rows, err := parseOpenerRows([]byte(`{"rows":[{"class":"sorceress","boss":"andariel","casts":8}]}`), profiles)
	if err != nil || len(rows) != 1 || rows[0].Casts == nil || *rows[0].Casts != 8 {
		t.Fatalf("good row: %v %v", rows, err)
	}
}

// The shipped file loads against the shipped profiles.
func TestShippedOpenerRowsLoad(t *testing.T) {
	if _, err := parseOpenerRows(mustRead(t, "classdata/staticboss.json"), loadClassData().profiles); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	b, err := classFS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
