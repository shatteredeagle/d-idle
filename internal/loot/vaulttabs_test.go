package loot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/vault"
)

// Card tabwire: the recorder with loot.vaultTabs on, over a real store and the shipped data/vault/tabs.json. Every test
// runs for two classes; the item model is class-free (code, type chain, ground label, quality, footprint).

var tabClasses = []d2.Class{d2.Sorceress, d2.Amazon}

type tabRig struct {
	*vaultRig
	seen []string
	logs *bytes.Buffer
	now  time.Time
}

func newTabRig(t *testing.T, class d2.Class) *tabRig {
	t.Helper()
	v := newVaultRig(t, class, 10)
	starters, stack, err := VaultTabOptions()
	if err != nil {
		t.Fatal(err)
	}
	v.st.Close()
	if v.st, err = vault.Open(t.TempDir(), "hero", vault.Options{NoSync: true, Tabs: func() bool { return true },
		StarterTabs: starters, StackTypes: stack}); err != nil {
		t.Fatal(err)
	}
	r := &tabRig{vaultRig: v, logs: &bytes.Buffer{}, now: time.Unix(5000, 0)}
	t.Cleanup(func() { r.st.Close() })
	r.l.e.Log = slog.New(slog.NewTextHandler(r.logs, nil))
	r.l.UseVault(&VaultWiring{API: v.api, Store: func() (VaultRecorder, error) { return r.st, nil },
		Seen: func(what string) { r.seen = append(r.seen, what) }})
	r.l.SetVaultSeams(func() time.Time { return r.now }, func() bool { return false })
	return r
}

var fillN int

// fill covers every free cell of tab with distinct 1x1 records (no stacks: every record has its own bytes).
func (r *tabRig) fill(t *testing.T, tab string) {
	t.Helper()
	o, err := r.st.Occupancy(tab)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < o.Tab.Rows; y++ {
		for x := 0; x < o.Tab.Cols; x++ {
			if !o.Free(x, y, 1, 1) {
				continue
			}
			fillN++
			it := vault.Item{Raw: fmt.Sprintf("ffff%08x", fillN),
				Code: "rin", Name: "Ring", Quality: 4, Chain: []string{"ring"}}
			if _, err := r.st.AddAt(it, &vault.At{Tab: tab, X: x, Y: y, W: 1, H: 1}, 0); err != nil {
				t.Fatalf("fill %s %d,%d: %v", tab, x, y, err)
			}
		}
	}
}

// placed is the position of the record made of the floor unit's bytes (nil: not recorded or on the shelf).
func (r *tabRig) placed(t *testing.T) []*vault.At {
	t.Helper()
	var out []*vault.At
	for _, rec := range r.st.Dump() {
		if !strings.HasPrefix(rec.Raw, "ffff") {
			out = append(out, rec.At)
		}
	}
	return out
}

func TestTabsTwoItemKindsPlaceAndStack(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		r.drop(t, "sst", d2.QualityMagic, 110, 100, "sword")
		r.drop(t, "r01", d2.QualityNormal, 111, 100, "el")
		r.drop(t, "r01", d2.QualityNormal, 112, 100, "el") // identical bytes: a second unit record, the same cell
		rep := r.pick(t)
		if len(rep.Vaulted) != 3 || r.clicks() != 0 {
			t.Fatalf("%v: vaulted %+v picked %+v clicks %d", cls, rep.Vaulted, rep.Picked, r.clicks())
		}
		var sword, el []vault.At
		for _, rec := range r.st.Dump() {
			if rec.At == nil {
				t.Fatalf("%v: %s went to the shelf", cls, rec.ID)
			}
			switch rec.Code {
			case "sst":
				sword = append(sword, *rec.At)
			case "r01":
				el = append(el, *rec.At)
			}
		}
		if len(sword) != 1 || sword[0].Tab != vault.MainTab || sword[0].W != 1 || sword[0].H != 3 {
			t.Errorf("%v: the sword takes its 1 by 3 footprint on the main tab: %+v", cls, sword)
		}
		if len(el) != 2 || el[0] != el[1] || el[0].W != 1 || el[0].H != 1 {
			t.Errorf("%v: two identical runes share a stack: %+v", cls, el)
		}
	}
}

func TestTabsChainOrderAffinityFirst(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		aff, _ := json.Marshal(map[string]any{"v": 1, "cells": map[string][]string{"rings": {"rare"}}})
		tabs := r.st.Tabs()
		t2 := tabs[2]
		t2.Aff, t2.AffTier = aff, 3
		if err := r.st.SetTab(t2, "test affinity"); err != nil {
			t.Fatal(err)
		}
		r.drop(t, "rin", d2.QualityRare, 110, 100, "rare ring")
		r.drop(t, "rin", d2.QualityMagic, 111, 100, "magic ring")
		r.pick(t)
		got := map[int]string{}
		for _, rec := range r.st.Dump() {
			if rec.At == nil {
				t.Fatalf("%v: %s unplaced", cls, rec.ID)
			}
			got[rec.Quality] = rec.At.Tab
		}
		if got[d2.QualityRare] != t2.ID || got[d2.QualityMagic] != vault.MainTab {
			t.Errorf("%v: the affinity tab claims the rare ring first, the magic ring goes to main: %v", cls, got)
		}
	}
}

func TestTabsOverflowToPlainTabs(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		r.fill(t, vault.MainTab)
		r.drop(t, "sst", d2.QualityMagic, 110, 100, "sword")
		r.pick(t)
		at := r.placed(t)
		if len(at) != 1 || at[0] == nil || at[0].Tab != r.st.Tabs()[1].ID {
			t.Fatalf("%v: a full main tab spills to the first plain tab: %+v", cls, at)
		}
	}
}

func TestTabsNowhereMissesOnceAndFiresSeenOnce(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		for _, tb := range r.st.Tabs() {
			r.fill(t, tb.ID)
		}
		r.drop(t, "sst", d2.QualityMagic, 110, 100, "a")
		r.drop(t, "qui", d2.QualityMagic, 111, 100, "b")
		rep := r.pick(t)
		r.pick(t) // a second pass neither walks, peeks again nor counts again
		if len(rep.Vaulted) != 0 || r.mv.n != 0 || r.clicks() != 0 {
			t.Fatalf("%v: vaulted %d walks %d clicks %d: an item nothing takes costs no step", cls, len(rep.Vaulted), r.mv.n, r.clicks())
		}
		if m := r.st.MissedDrops(); m.Count != 2 {
			t.Errorf("%v: missed %+v, want one per floor unit", cls, m)
		}
		if len(r.seen) != 1 || r.seen[0] != SeenVaultNowhere {
			t.Errorf("%v: seen %v, want one %s", cls, r.seen, SeenVaultNowhere)
		}
		if !strings.Contains(r.logs.String(), "no room for a") {
			t.Errorf("%v: the log names the shape: %s", cls, r.logs)
		}
	}
}

func TestTabsFilterDoor(t *testing.T) {
	for _, cls := range tabClasses {
		for _, on := range []bool{false, true} {
			r := newTabRig(t, cls)
			rs := lootrules.Starter()
			lootrules.ApplyFilter(rs, &lootrules.VaultFilter{On: on, Bases: map[string]string{"rin": lootrules.BaseSkip}})
			r.l.SetEngine(NewEngine(rs))
			r.drop(t, "rin", d2.QualityMagic, 110, 100, "ring")
			r.drop(t, "sst", d2.QualityMagic, 111, 100, "sword")
			r.pick(t)
			rings := 0
			for _, rec := range r.st.Dump() {
				if rec.Code == "rin" {
					rings++
				}
			}
			if want := map[bool]int{false: 1, true: 0}[on]; rings != want || len(r.st.Dump()) != 1+want {
				t.Errorf("%v filter on=%v: rings %d records %d", cls, on, rings, len(r.st.Dump()))
			}
			if m := r.st.MissedDrops(); m.Count != 0 || len(r.seen) != 0 {
				t.Errorf("%v filter on=%v: a filtered drop is not a miss: %+v seen %v", cls, on, m, r.seen)
			}
			if on && r.mv.n != 1 {
				t.Errorf("%v: walked %d times, want only to the sword", cls, r.mv.n)
			}
		}
	}
}

// What the bot picks up is unchanged: a gem the Vault preset picks up is recorded first and then clicked; a potion
// is never recorded.
func TestTabsRecordThenPickup(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		r.drop(t, "skz", d2.QualityNormal, 102, 100, "gem")
		r.drop(t, "hp1", d2.QualityNormal, 103, 100, "pot")
		r.pick(t)
		recs := r.st.Dump()
		if len(recs) != 1 || recs[0].Code != "skz" || recs[0].At == nil {
			t.Fatalf("%v: records %+v", cls, recs)
		}
		if r.clicks() == 0 {
			t.Errorf("%v: the gem is still picked up", cls)
		}
		r.pick(t)
		if n := len(r.st.Dump()); n != 1 {
			t.Errorf("%v: a pickup retry records again: %d records", cls, n)
		}
	}
}

func TestTabsFillLine(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		r.drop(t, "sst", d2.QualityMagic, 110, 100, "a")
		r.pick(t)
		f := r.l.VaultInfo().Fill
		if f == nil || f.FreeCells != 4*96-3 {
			t.Fatalf("%v: fill %+v", cls, f)
		}
		r.now = r.now.Add(vaultFillEvery)
		r.drop(t, "qui", d2.QualityMagic, 111, 100, "b")
		r.pick(t)
		line := r.logs.String()
		if !strings.Contains(line, "vault fill") || !strings.Contains(line, "cells_h=9") || !strings.Contains(line, "recorded_h=2") ||
			!strings.Contains(line, "free_cells=375") {
			t.Errorf("%v: %s", cls, line)
		}
	}
}

// With the knob off nothing of the chain runs: the item-count vault records without positions.
func TestTabsOffKeepsTheCountVault(t *testing.T) {
	v := newVaultRig(t, d2.Sorceress, 10)
	v.drop(t, "r01", d2.QualityNormal, 110, 100, "a")
	v.pick(t)
	if recs := v.st.Dump(); len(recs) != 1 || recs[0].At != nil || v.l.VaultInfo().Fill != nil {
		t.Fatalf("records %+v", recs)
	}
}

// moveOnWalk changes the store while the bot walks (as a player's drag on the page would).
type moveOnWalk struct {
	r    *tabRig
	t    *testing.T
	done bool
}

func (m *moveOnWalk) GoTo(context.Context, input.Point) error {
	if !m.done {
		m.done = true
		it := vault.Item{Raw: "ffffeeee", Code: "rin", Name: "Ring", Quality: 4, Chain: []string{"ring"}}
		if _, err := m.r.st.AddAt(it, &vault.At{Tab: vault.MainTab, X: 0, Y: 0, W: 1, H: 1}, 0); err != nil {
			m.t.Fatal(err)
		}
	}
	return nil
}

// A store that changed while the bot walked refuses the planned version (or, for a brand-new store whose version 0
// means "no check", the position); the recorder plans once more and the drop lands beside what arrived in between.
func TestTabsStaleVersionPlansAgain(t *testing.T) {
	for _, cls := range tabClasses {
		for _, used := range []bool{false, true} {
			r := newTabRig(t, cls)
			if used { // a store with history: the planned version is not 0, AddAt answers ErrStale
				it := vault.Item{Raw: "ffffdddd", Code: "rin", Name: "Ring", Quality: 4, Chain: []string{"ring"}}
				if _, err := r.st.AddAt(it, &vault.At{Tab: vault.MainTab, X: 7, Y: 11, W: 1, H: 1}, 0); err != nil || r.st.Version() == 0 {
					t.Fatal(err)
				}
			}
			r.l.mv = &moveOnWalk{r: r, t: t}
			r.drop(t, "sst", d2.QualityMagic, 110, 100, "sword")
			if rep := r.pick(t); len(rep.Vaulted) != 1 {
				t.Fatalf("%v used=%v: %+v\n%s", cls, used, rep, r.logs)
			}
			at := r.placed(t)
			if len(at) != 1 || at[0] == nil || at[0].Tab != vault.MainTab || at[0].X == 0 {
				t.Fatalf("%v used=%v: re-planned around the new record: %+v", cls, used, at)
			}
		}
	}
}

// Card revealanim: the first nowhere miss sends the drop behind it (item, quality, footprint, ground position, the
// hero's position) through SeenMiss, once; without SeenMiss the plain Seen goes out as before.
func TestTabsNowhereSeenMissCarriesTheDrop(t *testing.T) {
	for _, cls := range tabClasses {
		r := newTabRig(t, cls)
		var got []SeenMiss
		var what []string
		r.l.vault.w.SeenMiss = func(w string, m SeenMiss) { what = append(what, w); got = append(got, m) }
		for _, tb := range r.st.Tabs() {
			r.fill(t, tb.ID)
		}
		r.drop(t, "sst", d2.QualityMagic, 110, 100, "a")
		r.drop(t, "qui", d2.QualityMagic, 111, 100, "b")
		r.pick(t)
		r.pick(t)
		if len(got) != 1 || what[0] != SeenVaultNowhere || len(r.seen) != 0 {
			t.Fatalf("%v: SeenMiss %v plain %v, want one SeenMiss and no plain event", cls, got, r.seen)
		}
		m := got[0]
		if m.Quality != "magic" || m.W < 1 || m.H < 1 || !m.HasPos || m.Y != 100 || (m.X != 110 && m.X != 111) {
			t.Errorf("%v: payload %+v", cls, m)
		}
	}
}
