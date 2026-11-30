package main

import (
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/watch"
)

// The preview through the real desk on two classes: the edited list against the saved one in the same situation, the
// Sorceress's blocked Lightning skipped with the plain words, and the notes about the edited list.
func TestLoadoutPreviewDeskTwoClasses(t *testing.T) {
	for _, tc := range []struct {
		class      d2.Class
		key        string
		skills     []string
		saved      []string
		edited     []string
		preset     string
		cast, aura string
		savedCast  string
		note       string
	}{
		{d2.Paladin, "paladin", []string{"Zeal", "Might", "Holy Fire", "Holy Bolt"}, []string{"Holy Fire", "Holy Bolt", "Zeal"}, []string{"Might", "Zeal", "Holy Bolt"},
			"caster", "Zeal", "Might", "Holy Bolt", "melee_first:Zeal:Holy Bolt"},
		{d2.Sorceress, "sorceress", []string{"Ice Bolt", "Frozen Armor", "Lightning"}, []string{"Frozen Armor", "Ice Bolt"}, []string{"Frozen Armor", "Lightning", "Ice Bolt"},
			"pack", "Ice Bolt", "", "Ice Bolt", "blocked:Lightning"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			w, _ := testLoadoutWire(t, tc.class, 20, tc.skills...)
			if _, err := w.Put("", ownFile(tc.key, tc.saved...)); err != nil {
				t.Fatal(err)
			}
			v, err := w.Preview(ownFile(tc.key, tc.edited...), tc.preset, nil)
			if err != nil {
				t.Fatal(err)
			}
			if v.Cast != tc.cast || v.Aura != tc.aura || v.SavedCast != tc.savedCast || v.Same != (tc.cast == tc.savedCast && v.SavedAura == tc.aura) {
				t.Errorf("picks %q/%q, saved %q/%q same %v", v.Cast, v.Aura, v.SavedCast, v.SavedAura, v.Same)
			}
			ids := []string{}
			for _, n := range v.Notes {
				ids = append(ids, n.ID)
			}
			if !slices.Contains(ids, tc.note) {
				t.Errorf("notes %v, want %s", ids, tc.note)
			}
			for _, l := range v.Lanes {
				for _, r := range l.Rows {
					if r.Skill == "Lightning" && (r.State != loadout.RowSkipped || r.Why != "not supported yet") {
						t.Errorf("Lightning: %+v", r)
					}
				}
			}
			var pe *watch.PanelError
			if _, err := w.Preview(ownFile(tc.key, "Zeal"), "nope", nil); !errors.As(err, &pe) || pe.Code != "situation" {
				t.Errorf("unknown preset: %v", err)
			}
			if _, err := w.Preview(ownFile("druid", "Zeal"), "boss", nil); !errors.As(err, &pe) || pe.Code != loadout.CodeClassMismatch {
				t.Errorf("other class: %v", err)
			}
		})
	}
}

type fakeUnlocks struct {
	open map[string]bool
	seen []string
}

func (f *fakeUnlocks) Allowed(id string) bool { return f.open[id] }
func (f *fakeUnlocks) Seen(what string) {
	f.seen = append(f.seen, what)
	if what == advisorSavesEvent {
		f.open[advisorApplyUnlock] = true
	}
	if what == amountsSavesEvent {
		f.open[amountsUnlock] = true
	}
}
func (f *fakeUnlocks) Teaser(string) string { return "Save a loadout of your own three times." }

// The advisor: off by default, dismissals per hero, and the third own save opens Apply.
func TestLoadoutAdvisorEarnedApply(t *testing.T) {
	hero := "Palli"
	u := &fakeUnlocks{open: map[string]bool{}}
	a := &advisorWire{path: filepath.Join(t.TempDir(), "loadout-advisor-p.json"), hero: func() string { return hero }, unlocks: u, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	v, err := a.Advisor()
	if err != nil || v.Show || v.Apply || v.Caption != "Not yet earned" || v.Teaser == "" {
		t.Fatalf("default %+v %v", v, err)
	}
	on := true
	if v, _ = a.SetAdvisor(watch.LoadoutAdvisorChange{Show: &on}); !v.Show {
		t.Fatal("show")
	}
	if v, _ = a.SetAdvisor(watch.LoadoutAdvisorChange{Dismiss: "all_mana"}); !slices.Equal(v.Dismissed, []string{"all_mana"}) {
		t.Fatalf("dismissed %v", v.Dismissed)
	}
	hero = "Sorci"
	if v, _ = a.Advisor(); len(v.Dismissed) != 0 || !v.Show {
		t.Fatalf("another hero keeps the account setting, not the dismissals: %+v", v)
	}
	w, _ := testLoadoutWire(t, d2.Paladin, 20, "Zeal", "Might")
	d := countingDesk{LoadoutDesk: w, onOwn: a.ownSaved}
	rev := ""
	for i := 0; i < 3; i++ {
		lv, err := d.Put(rev, ownFile("paladin", "Zeal"))
		if err != nil {
			t.Fatal(err)
		}
		rev = lv.Rev
		if got := a.unlocks.Allowed(advisorApplyUnlock); got != (i == 2) {
			t.Fatalf("after save %d Apply earned %v", i+1, got)
		}
	}
	if _, err := d.Put(rev, followFile("paladin", "example")); err != nil {
		t.Fatal(err)
	}
	if v, _ = a.Advisor(); !v.Apply || v.Caption != "" {
		t.Fatalf("earned: %+v", v)
	}
	if _, ok := any(d).(watch.LoadoutPreviewDesk); !ok {
		t.Fatal("the counting desk keeps the preview")
	}
	var pe *watch.PanelError
	if _, err := a.SetAdvisor(watch.LoadoutAdvisorChange{}); !errors.As(err, &pe) {
		t.Errorf("an empty change is refused: %v", err)
	}
}

// Choosing a word's amount is its own unlock: the fifth own save opens it, a locked amount is refused with
// word_amount_locked (the default is always fine), for a Paladin and a Sorceress.
func TestLoadoutAmountsUnlock(t *testing.T) {
	for _, tc := range []struct {
		class       d2.Class
		skill, name string
	}{{d2.Paladin, "Zeal", "paladin"}, {d2.Sorceress, "Ice Bolt", "sorceress"}} {
		t.Run(tc.name, func(t *testing.T) {
			u := &fakeUnlocks{open: map[string]bool{}}
			a := &advisorWire{path: filepath.Join(t.TempDir(), "adv.json"), hero: func() string { return "Palli" }, unlocks: u, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
			w, _ := testLoadoutWire(t, tc.class, 20, tc.skill, "Might")
			d := countingDesk{LoadoutDesk: w, onOwn: a.ownSaved, amountsOpen: a.amountsOpen}
			amount := func(n int) []byte {
				return []byte(`{"schema":"didle.loadout/1","class":"` + tc.name + `","follow":"","slots":[{"skill":"` + tc.skill + `","when":[{"word":"hurt","n":` + strconv.Itoa(n) + `}]}]}`)
			}
			var pe *loadout.Error
			if _, err := d.Put("", amount(25)); !errors.As(err, &pe) || pe.Problems[0].Code != loadout.CodeAmountLocked {
				t.Fatalf("locked amount: %v", err)
			}
			if _, err := d.Put("", amount(50)); errors.As(err, &pe) && pe.Problems[0].Code == loadout.CodeAmountLocked {
				t.Fatalf("the default amount is not an amount choice: %v", err)
			}
			if v, _ := a.Advisor(); v.Amounts || v.AmountsTeaser == "" {
				t.Fatalf("locked view %+v", v)
			}
			rev := ""
			for i := 0; i < amountsSavesNeeded; i++ {
				lv, err := d.Put(rev, ownFile(tc.name, tc.skill))
				if err != nil {
					t.Fatal(err)
				}
				rev = lv.Rev
				if got := u.Allowed(amountsUnlock); got != (i == amountsSavesNeeded-1) {
					t.Fatalf("after save %d amounts earned %v", i+1, got)
				}
			}
			if v, _ := a.Advisor(); !v.Amounts || v.AmountsTeaser != "" {
				t.Fatalf("earned view %+v", v)
			}
			if _, err := d.Put(rev, amount(25)); errors.As(err, &pe) && pe.Problems[0].Code == loadout.CodeAmountLocked {
				t.Fatalf("earned amounts still refused: %v", err)
			}
		})
	}
}

type fakeSheet struct {
	cur  string
	sets []string
}

func (f *fakeSheet) Set(row, opt string) (watch.PolicyChange, bool, error) {
	f.sets = append(f.sets, row+"="+opt)
	f.cur = opt
	return watch.PolicyChange{}, true, nil
}

func (f *fakeSheet) View() (watch.PolicyView, error) {
	return watch.PolicyView{Rows: []watch.PolicyRowView{{ID: "stance", Current: f.cur}}}, nil
}

// Survival on two classes: the dial goes through the stance row, the sliders through the tuner, Custom keeps its base,
// a stale revision and a measured run are refused, and a custom choice is put back after the class is settled.
func TestLoadoutSurvivalDeskTwoClasses(t *testing.T) {
	for _, tc := range []struct {
		class, start string
		aggrChicken  float64
	}{{"Paladin", "aggressive", 22}, {"Sorceress", "default", 20}} {
		t.Run(tc.class, func(t *testing.T) {
			sheet := &fakeSheet{cur: tc.start}
			var edits []map[string]*float64
			knobs := func(e map[string]*float64) error { edits = append(edits, e); return nil }
			s, err := newSurvivalWire(t.TempDir(), func() string { return "Hero" }, func() string { return tc.class }, sheet, knobs, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err != nil {
				t.Fatal(err)
			}
			measured := false
			s.measured = func() bool { return measured }
			v, err := s.Survival()
			if err != nil || v.Rev != "" || v.Choice.Dial != s.table.DialOfStance(tc.start) || len(v.Table.Sliders) != 3 {
				t.Fatalf("start %+v %v", v, err)
			}
			for _, sl := range v.Table.Sliders {
				for _, w := range append(sl.Stops, sl.Title) {
					if strings.ContainsAny(w, "0123456789") {
						t.Errorf("a number on the page: %q", w)
					}
				}
			}
			v, err = s.PutSurvival("", loadout.SurvivalChoice{Dial: "aggressive"})
			if err != nil || v.Choice.Dial != "aggressive" || sheet.cur != "aggressive" || *edits[len(edits)-1]["combat.chickenPct"] != tc.aggrChicken {
				t.Fatalf("aggressive: %+v %v %v", v, err, sheet.sets)
			}
			v, err = s.PutSurvival(v.Rev, loadout.SurvivalChoice{Dial: loadout.DialCustom, Base: "aggressive", Stops: []int{0, 3, 3}})
			if err != nil || v.Choice.Dial != loadout.DialCustom || v.Choice.Base != "aggressive" || *edits[len(edits)-1]["combat.drinkLifePct"] != 80 {
				t.Fatalf("custom: %+v %v", v, err)
			}
			if _, err := s.PutSurvival("stale", loadout.SurvivalChoice{Dial: "balanced"}); !errors.As(err, new(watch.LoadoutConflict)) {
				t.Errorf("stale revision: %v", err)
			}
			var se *loadout.SurvivalError
			if _, err := s.PutSurvival(v.Rev, loadout.SurvivalChoice{Dial: "reckless"}); !errors.As(err, &se) || se.Code != "dial" {
				t.Errorf("unknown dial word: %v", err)
			}
			n := len(edits)
			s.reapply()
			if len(edits) != n+1 || *edits[n]["combat.drinkLifePct"] != 80 {
				t.Errorf("reapply after the class start: %v", edits[n:])
			}
			measured = true
			if _, err := s.PutSurvival(v.Rev, loadout.SurvivalChoice{Dial: "balanced"}); !errors.Is(err, watch.ErrLoadoutMeasured) {
				t.Errorf("measured run: %v", err)
			}
			measured = false
			v, err = s.PutSurvival(v.Rev, loadout.SurvivalChoice{Dial: "balanced"})
			if err != nil || sheet.cur != "default" || edits[len(edits)-1]["combat.drinkLifePct"] != nil {
				t.Errorf("balanced resets the knobs: %+v %v", v, err)
			}
		})
	}
}
