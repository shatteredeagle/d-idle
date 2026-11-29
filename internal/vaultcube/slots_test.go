package vaultcube

import (
	"errors"
	"testing"

	"d2lod-bot/internal/vault"
)

func ip(n int) *int { return &n }

func slotIDs(v View) []string {
	var out []string
	for _, s := range v.Slots {
		out = append(out, s.ID)
	}
	return out
}

// Put, move inside, refusals (stale, overlap, outside, full) and take, kept across a restart. Two heroes: nothing here
// depends on the class (no skill, no class table), the vault is per hero.
func TestSlotsPutMoveTakePersist(t *testing.T) {
	for _, hero := range []string{"sorceress", "necromancer"} {
		r := newRig(t, hero)
		gems := r.put("gcs", 3, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
		armor := r.put("tst1", 1, vault.At{Tab: vault.MainTab, X: 1, Y: 0, W: 2, H: 3})
		d := r.desk()
		d.Observe(true)
		v := d.View()
		if v.Cols != 3 || v.Rows != 4 || v.CVer != 0 || len(v.Slots) != 0 {
			t.Fatalf("%s: empty cube view %+v", hero, v)
		}
		v, err := d.Slots(Request{Op: OpPut, CVer: 0, Put: []Put{{ID: gems[0], X: ip(2), Y: ip(3)}}})
		if err != nil || v.CVer != 1 || len(v.Slots) != 1 || v.Slots[0].X != 2 || v.Slots[0].Y != 3 || v.Slots[0].Code != "gcs" {
			t.Fatalf("%s: put %+v %v", hero, v, err)
		}
		if _, err := d.Slots(Request{Op: OpPut, CVer: 0, Put: []Put{{ID: gems[1]}}}); !errors.Is(err, ErrStale) {
			t.Fatalf("%s: stale cver: %v", hero, err)
		}
		if _, err := d.Slots(Request{Op: OpPut, CVer: 1, Put: []Put{{ID: gems[1], X: ip(2), Y: ip(3)}}}); !errors.Is(err, ErrOverlap) {
			t.Fatalf("%s: overlap: %v", hero, err)
		}
		if _, err := d.Slots(Request{Op: OpPut, CVer: 1, Put: []Put{{ID: armor[0], X: ip(2), Y: ip(0)}}}); !errors.Is(err, ErrOutside) {
			t.Fatalf("%s: outside: %v", hero, err)
		}
		// a stack drag: two units, first fit, and the 2 by 3 armor at the first free 2 by 3 hole
		v, err = d.Slots(Request{Op: OpPut, CVer: 1, Put: []Put{{ID: gems[1]}, {ID: gems[2]}, {ID: armor[0]}}})
		if err != nil || len(v.Slots) != 4 {
			t.Fatalf("%s: batch put %+v %v", hero, v, err)
		}
		at := map[string][2]int{}
		for _, s := range v.Slots {
			at[s.ID] = [2]int{s.X, s.Y}
		}
		if at[gems[1]] != [2]int{0, 0} || at[gems[2]] != [2]int{1, 0} || at[armor[0]] != [2]int{0, 1} {
			t.Fatalf("%s: first fit %v", hero, at)
		}
		// move inside the cube
		if v, err = d.Slots(Request{Op: OpPut, CVer: v.CVer, Put: []Put{{ID: gems[0], X: ip(2), Y: ip(1)}}}); err != nil {
			t.Fatalf("%s: move inside: %v", hero, err)
		}
		if _, err := d.Slots(Request{Op: OpTake, CVer: v.CVer, Take: []string{"nope"}}); !errors.Is(err, ErrInput) {
			t.Fatalf("%s: take unknown: %v", hero, err)
		}
		if v, err = d.Slots(Request{Op: OpTake, CVer: v.CVer, Take: []string{gems[2]}}); err != nil || len(v.Slots) != 3 {
			t.Fatalf("%s: take %+v %v", hero, v, err)
		}
		// a restart: the cube still holds what was left in it, at the same version
		r.restart()
		d2 := r.desk()
		v2 := d2.View()
		if v2.CVer != v.CVer || len(v2.Slots) != 3 {
			t.Fatalf("%s: after restart %+v, want %+v", hero, v2, v)
		}
		// the record keeps its vault position: the vault does not know the cube
		if x, _ := r.st.Get(gems[0]); x.At == nil || x.At.Tab != vault.MainTab {
			t.Fatalf("%s: record moved in the vault: %+v", hero, x.At)
		}
	}
}

func TestSlotsGateAndBusyRecords(t *testing.T) {
	r := newRig(t, "barbarian")
	ids := r.put("gcs", 2, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	d := r.desk()
	if _, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}}}); !errors.Is(err, ErrNoCube) {
		t.Fatalf("before the cube: %v", err)
	}
	d.Observe(true)
	d.Measured = func() bool { return true }
	if _, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}}}); !errors.Is(err, ErrMeasured) {
		t.Fatalf("measured: %v", err)
	}
	d.Measured = nil
	if err := r.st.Pin(ids[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[1]}}}); !errors.Is(err, ErrInput) {
		t.Fatalf("pinned: %v", err)
	}
	if _, err := d.Slots(Request{Op: "drop"}); !errors.Is(err, ErrInput) {
		t.Fatalf("bad op: %v", err)
	}
	d.Size = nil
	if _, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}}}); !errors.Is(err, ErrFootprint) {
		t.Fatalf("no sizes: %v", err)
	}
	r.on = false
	r.restart()
	if _, err := r.desk().Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}}}); !errors.Is(err, ErrOff) {
		t.Fatalf("tabs off: %v", err)
	}
}

// Combine settles the cube: the consumed inputs leave, an unused input stays, the result comes in. A random row and a
// refusal leave the cube as it was.
func TestSlotsAfterCombine(t *testing.T) {
	for _, hero := range []string{"sorceress", "paladin"} {
		r := newRig(t, hero)
		ids := r.put("gcs", 4, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
		d := r.desk()
		d.Observe(true)
		v, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}, {ID: ids[1]}, {ID: ids[2]}}})
		if err != nil {
			t.Fatal(err)
		}
		// a random row first: nothing consumed, the cube unchanged
		r.recipe([]string{"gcs", "gcs", "gcs"})
		if _, err := d.Combine(ctx, Request{IDs: slotIDs(v), Key: "rnd"}); !errors.Is(err, ErrCannotYet) {
			t.Fatalf("%s: random row: %v", hero, err)
		}
		if v2 := d.View(); v2.CVer != v.CVer || len(v2.Slots) != 3 {
			t.Fatalf("%s: a refused combine changed the cube: %+v", hero, v2)
		}
		r.recipe([]string{"gcs", "gcs", "gcs"}, rec("gfs", 2))
		o, err := d.Combine(ctx, Request{IDs: slotIDs(v), Key: "ok1"})
		if err != nil {
			t.Fatalf("%s: %v", hero, err)
		}
		v = d.View()
		if len(v.Slots) != 1 || v.Slots[0].ID != o.Made[0] || v.Slots[0].Code != "gfs" || v.Slots[0].X != 0 || v.Slots[0].Y != 0 {
			t.Fatalf("%s: cube after combine %+v", hero, v.Slots)
		}
		// the result may be taken out at once (a take is only a cube change)
		if _, err := d.Slots(Request{Op: OpTake, CVer: v.CVer, Take: []string{o.Made[0]}}); err != nil {
			t.Fatal(err)
		}
	}
}

// A record that leaves the vault by another path (sold, discarded) leaves the cube's view at once.
func TestSlotsDropGoneRecords(t *testing.T) {
	r := newRig(t, "sorceress")
	ids := r.put("gcs", 2, vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1})
	d := r.desk()
	d.Observe(true)
	if _, err := d.Slots(Request{Op: OpPut, Put: []Put{{ID: ids[0]}, {ID: ids[1]}}}); err != nil {
		t.Fatal(err)
	}
	if err := r.st.Discard(ids[0], "test"); err != nil {
		t.Fatal(err)
	}
	if got := slotIDs(d.View()); len(got) != 1 || got[0] != ids[1] {
		t.Fatalf("view %v", got)
	}
}
