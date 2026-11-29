package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultcube"
	"d2lod-bot/internal/vaultkeep"
	"d2lod-bot/internal/watch"
)

// The wired cube end to end for two heroes (the desk is build neutral; two classes as the build rule asks): closed until
// a snapshot shows the Horadric Cube, the flag then sticky in the journal next to the vault log, three chipped gems
// combined into one flawed gem through the player chain, the bot's vault step idle when no order is open.
func TestCubeWire(t *testing.T) {
	ctx := context.Background()
	tables := synthTables(t)
	misc := "name\tcode\ttype\tinvwidth\tinvheight\nChipped Sapphire\tgcv\tgem0\t1\t1\nFlawed Sapphire\tgfv\tgem1\t1\t1\nHoradric Cube\tbox\tbox\t2\t2\n"
	if err := os.WriteFile(filepath.Join(tables, "misc.tsv"), []byte(misc), 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := data.Load(tables)
	if err != nil {
		t.Fatal(err)
	}
	for _, hero := range []string{"Sorcy", "Pally"} {
		t.Run(hero, func(t *testing.T) {
			cubeOwnedSeen.Store(false)
			cubeChecked.Store(false)
			var seen []string
			sink := func(w string) { seen = append(seen, w) }
			vaultSeenSink.Store(&sink)
			t.Cleanup(func() { vaultSeenSink.Store(nil) })
			root := t.TempDir()
			home := vaultHomeFor(root)
			home.setTabs(func() bool { return true })
			st, err := home.Open(hero)
			if err != nil {
				t.Fatal(err)
			}
			chipped := d2dctl.FakeRecord(0, "gcv", 2, 10, "")
			var ids, raws []string
			for i := 0; i < 3; i++ {
				r, err := st.Add(vault.Item{Raw: chipped.Norm, Code: "gcv", Name: "Chipped Sapphire", Quality: 2, Ilvl: 10, Identified: true})
				if err != nil {
					t.Fatal(err)
				}
				ids, raws = append(ids, r.ID), append(raws, chipped.Norm)
			}
			fake := d2dctl.NewVaultFake(hero)
			fake.Cube = map[string]d2dctl.CubeResult{d2dctl.CubeKey(raws): {Row: 3, Deterministic: true, Out: []d2dctl.VaultRecord{d2dctl.FakeRecord(0, "gfv", 2, 10, "")}}}
			desk := newVaultCube(home, fake, db, func() string { return hero }, nil)
			var lines []string
			desk.Log = func(l string) { lines = append(lines, l) }
			snap := cubeSnap(db, func() *vaultcube.Desk { return desk })

			if _, err := desk.Combine(ctx, vaultcube.Request{IDs: ids, Key: "k1"}); err == nil || !strings.Contains(err.Error(), "Horadric Cube") {
				t.Fatalf("before the cube: %v", err)
			}
			snap(&d2.Snapshot{Inventory: &d2.Inventory{Items: []d2.Unit{{Class: 0, Item: &d2.Item{Where: d2.ContInventory}}}}})
			if desk.CubeOwned() || cubeOwnedSeen.Load() || len(seen) != 0 {
				t.Fatalf("a gem opened the cube: seen %v", seen)
			}
			snap(&d2.Snapshot{Inventory: &d2.Inventory{Items: []d2.Unit{{Class: 2, Item: &d2.Item{Where: d2.ContStash}}}}})
			if !desk.CubeOwned() || !cubeOwnedSeen.Load() {
				t.Fatal("the cube in the stash did not open the cube")
			}
			if len(seen) != 1 || seen[0] != SeenCubeOwned {
				t.Fatalf("the ladder event: %v", seen)
			}
			// a restart: the journal's flag sends the event again at the first snapshot, cube or not
			cubeOwnedSeen.Store(false)
			cubeChecked.Store(false)
			snap(&d2.Snapshot{Inventory: &d2.Inventory{}})
			if len(seen) != 2 {
				t.Fatalf("after a restart: %v", seen)
			}
			// sticky: a new desk over the same journal (a restart) is open without a snapshot
			if again := newVaultCube(home, fake, db, func() string { return hero }, nil); !again.CubeOwned() {
				t.Fatal("the flag did not survive a restart")
			}

			// a deterministic row: the inputs are archived, the output is a new record placed on a tab
			bound := map[string]bool{}
			o, err := desk.Combine(ctx, vaultcube.Request{IDs: ids, Key: "k1"})
			if err != nil || o.State != vaultcube.Done || len(o.Made) != 1 {
				t.Fatalf("combine: %+v %v", o, err)
			}
			for _, r := range st.Dump() {
				bound[r.Code+":"+string(r.State)] = true
			}
			if !bound["gfv:"+string(vault.Recorded)] || !bound["gcv:"+string(vault.Discarded)] || bound["gcv:"+string(vault.Recorded)] {
				t.Fatalf("vault after combine: %v", bound)
			}
			out, _ := st.Get(o.Made[0])
			if out.Name != "Flawed Sapphire" || out.At == nil || out.Found.Zone != vaultcube.FoundZone || len(st.Held()) != 0 {
				t.Fatalf("output record: %+v held %v", out, st.Held())
			}
			if !strings.HasPrefix(strings.Join(lines, "\n"), "vault cube: ") {
				t.Fatalf("evidence line: %q", lines)
			}

			k := &vaultkeep.Keeper{Store: func() *vault.Store { return st }}
			dep := keepShop{k: k, shop: func() *vaultkeep.Shop { return nil }, cube: func() *vaultcube.Desk { return desk }}
			if dep.Pending() != 0 {
				t.Fatalf("nothing open, pending %d", dep.Pending())
			}

			// an order a restart left queued (written as the desk writes it): the bot's vault step finishes it once
			var more []string
			for i := 0; i < 3; i++ {
				r, err := st.Add(vault.Item{Raw: chipped.Norm, Code: "gcv", Name: "Chipped Sapphire", Quality: 2, Ilvl: 10, Identified: true})
				if err != nil {
					t.Fatal(err)
				}
				more = append(more, r.ID)
			}
			j := map[string]any{"v": 1, "owned": true, "orders": []vaultcube.Order{{Key: "k9", ID: "vc-k9", Inputs: more, Raws: raws, State: vaultcube.Queued, At: 1}}}
			b, _ := json.Marshal(j)
			if err := os.WriteFile(filepath.Join(vault.HeroDir(root, hero), "cube.json"), b, 0o600); err != nil {
				t.Fatal(err)
			}
			desk = newVaultCube(home, fake, db, func() string { return hero }, nil)
			if dep.Pending() != 1 {
				t.Fatalf("the open order is pending work for the bot step: %d", dep.Pending())
			}
			got := dep.Run(ctx)
			if len(got) != 1 || !strings.Contains(got[0], "vault cube: order vc-k9 resumed: done") || dep.Pending() != 0 {
				t.Fatalf("resume: %q pending %d", got, dep.Pending())
			}
			if n := len(dep.Run(ctx)); n != 0 {
				t.Fatalf("a second step did something: %d lines", n)
			}
			st.Close()
		})
	}
}

// bindVaultTabs hangs the cube route on the watch screen; a desk-less route answers "not available" by itself.
func TestBindVaultTabsMountsTheCube(t *testing.T) {
	f := &watch.Fun{}
	bindVaultTabs(f)
	if f.VaultCube != vaultCubeAPI {
		t.Fatal("the cube route is not bound")
	}
}
