package vaultkeep

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
	"d2lod-bot/internal/vaulttabs"
)

// tabsStore reopens the rig's store with tabs on (main plus one plain 2 by 2 tab) and sets the player chain the way
// cmd/d2bot wireTidy does: the placer and the footprint table are the same ones the Tidy plan uses.
func (r *rig) tabsStore(t *testing.T) {
	t.Helper()
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	size := func(string) (int, int, bool) { return 2, 2, true }
	_ = r.st.Close()
	st, err := vault.OpenHero(r.dir, r.hero, vault.Options{Capacity: func() int { return r.cap }, NoSync: true, Now: func() time.Time { return t0 },
		Tabs: func() bool { return true }, Footprint: size,
		StarterTabs: []vault.Tab{{ID: vault.MainTab, Kind: vault.KindMain, Name: "Main", Cols: 2, Rows: 2}, {ID: "t1", Kind: vault.KindPlain, Cols: 2, Rows: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	r.st = st
	r.k.Placer, r.k.Footprint = vaultplace.New(cfg), size
	r.k.TidyPlacer, r.k.TidySize = r.k.Placer, size
}

// zeroMoves fails when the Tidy plan would move anything: a placed item is already where the plan wants it.
func (r *rig) zeroMoves(t *testing.T, want int) {
	t.Helper()
	plan := vaulttabs.PlanTidy(r.k.TidyPlacer, r.k.TidySize, r.st, nil)
	if len(plan.Moves) != 0 || plan.Same != want {
		t.Fatalf("tidy after the player chain: moves %d, same %d (want 0 and %d): %+v", len(plan.Moves), plan.Same, want, plan)
	}
}

// The order-flow Equip puts the displaced piece on a tab, and a Tidy after it has nothing to do.
func TestEquipOrderDisplacedIsPositionedThenTidyIsQuiet(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, h := equipRig(t, class)
			r.tabsStore(t)
			h.wear("head", "cap", "oldhelm")
			id := r.addID(1, "cap")
			r.order(id, "")
			r.run()
			n := 0
			for _, rec := range r.st.Dump() {
				if rec.State == vault.Recorded && rec.Name == "Old oldhelm" {
					n++
					if rec.At == nil || rec.At.Tab != vault.MainTab {
						t.Fatalf("displaced piece not positioned on main: %+v", rec.At)
					}
				}
			}
			if n != 1 {
				t.Fatalf("displaced records: %d", n)
			}
		})
	}
}

// Direct Equip, then chain-then-plan: the displaced piece sits on the main tab and PlanTidy has zero moves.
func TestDirectEquipDisplacedThenTidyIsQuiet(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			d := directRig(t, class)
			d.tabsStore(t)
			d.wearOld("head", "cap", "Old Cap")
			id := d.add(10, "cap", "new")
			if res := d.k.EquipEnqueue(context.Background(), id, "", false); !res.OK {
				t.Fatalf("equip: %+v", res)
			}
			placed := 0
			for _, r := range d.st.Dump() {
				if r.State == vault.Recorded && r.Found.Zone == "previously worn" {
					placed++
					if r.At == nil || r.At.Tab != vault.MainTab {
						t.Fatalf("displaced piece not on main: %+v", r.At)
					}
				}
			}
			if placed != 1 {
				t.Fatalf("displaced records: %d", placed)
			}
			d.zeroMoves(t, d.live(""))
		})
	}
}

// A stowed charm enters by the same chain (recordItem -> addPlayer).
func TestStowIsPositionedThenTidyIsQuiet(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, _ := carryRig(t, class)
			r.tabsStore(t)
			ctx := context.Background()
			id := r.charm(1, "cm1", 4, true)
			if res := r.k.Carry(ctx, id); !res.OK {
				t.Fatalf("carry: %+v", res)
			}
			if res := r.k.Stow(ctx, id); !res.OK {
				t.Fatalf("stow: %+v", res)
			}
			for _, rec := range r.st.Dump() {
				if rec.State == vault.Recorded {
					if rec.At == nil || rec.At.Tab != vault.MainTab {
						t.Fatalf("stowed charm not on main: %+v", rec.At)
					}
				}
			}
			r.zeroMoves(t, 1)
		})
	}
}
