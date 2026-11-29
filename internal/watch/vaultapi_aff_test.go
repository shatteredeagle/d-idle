package watch

import (
	"encoding/json"
	"testing"

	"d2lod-bot/internal/vault"
)

// Card shopui: the affinity of a plain tab is set within the tier it owns, refused above it, on the main tab and with
// unknown words; null clears it. The tabs block carries the editor's grid.
func TestVaultTabAffinity(t *testing.T) {
	r := newTabsRig(t)
	rareCol := mv{"weapons": []string{"rare"}, "body": []string{"rare"}, "helms": []string{"rare"}, "shields": []string{"rare"}, "gloves": []string{"rare"},
		"boots": []string{"rare"}, "belts": []string{"rare"}, "rings": []string{"rare"}, "amulets": []string{"rare"}, "charms": []string{"rare"}, "jewels": []string{"rare"}}
	aff := func(id string, a any) (int, VaultTabsReply) {
		return r.post(t, VaultTabsRoute, mv{"ver": r.s.Version(), "affinity": mv{"id": id, "aff": a}})
	}
	if c, rep := aff("main", mv{"v": 1, "cells": rareCol}); c != 409 || rep.Code != VaultCodeAffKind {
		t.Fatalf("main tab: %d %+v", c, rep)
	}
	if c, rep := aff("t1", mv{"v": 1, "cells": rareCol}); c != 409 || rep.Code != VaultCodeAffTier {
		t.Fatalf("tier 0: %d %+v", c, rep)
	}
	t1, _ := tabOf(r.s, "t1")
	t1.AffTier = 1
	if err := r.s.SetTab(t1, "test: tier A bought"); err != nil {
		t.Fatal(err)
	}
	if c, rep := aff("t1", mv{"v": 1, "cells": mv{"gloves": []string{"rare"}}}); c != 409 || rep.Code != VaultCodeAffTier {
		t.Fatalf("rare gloves need tier C: %d %+v", c, rep)
	}
	if c, rep := aff("t1", mv{"v": 1, "cells": mv{"nosuch": []string{"rare"}}}); c != 400 || rep.Code != VaultCodeAff {
		t.Fatalf("unknown row: %d %+v", c, rep)
	}
	if c, rep := aff("t1", mv{"v": 1, "cells": rareCol}); c != 200 || !rep.OK {
		t.Fatalf("rare column at tier A: %d %+v", c, rep)
	}
	_, v := getVault(t, r.a, "/api/vault")
	if v.Tabs.Affinity == nil || len(v.Tabs.Affinity.Rows) == 0 || v.Tabs.Affinity.Other != "other" || len(v.Tabs.Affinity.Rarities) != 5 {
		t.Fatalf("grid %+v", v.Tabs.Affinity)
	}
	var got struct {
		Cells map[string][]string `json:"cells"`
	}
	if err := json.Unmarshal(v.Tabs.Tabs[1].Aff, &got); err != nil || len(got.Cells["gloves"]) != 1 {
		t.Fatalf("stored affinity %s %v", v.Tabs.Tabs[1].Aff, err)
	}
	if c, _ := aff("t1", nil); c != 200 {
		t.Fatalf("clear: %d", c)
	}
	if t1, _ = tabOf(r.s, "t1"); len(t1.Aff) != 0 && string(t1.Aff) != "null" {
		t.Fatalf("cleared affinity %s", t1.Aff)
	}
}

// Card shopui: a currency tab shows its per-type cap and the key each slot counts under.
func TestVaultCurrencyTabCap(t *testing.T) {
	r := newTabsRig(t)
	if err := r.s.SetTab(vault.Tab{ID: "gems", Kind: "gems", CapTier: 1}, "test: gem tab bought"); err != nil {
		t.Fatal(err)
	}
	if c, rep := r.post(t, VaultMoveRoute, mv{"ver": r.s.Version(), "moves": []mv{move(r.gems[0], "gems"), move(r.gems[1], "gems")}}); c != 200 {
		t.Fatalf("gems into the gem tab: %d %+v", c, rep)
	}
	_, v := getVault(t, r.a, "/api/vault")
	var gt *VaultTabView
	for i := range v.Tabs.Tabs {
		if v.Tabs.Tabs[i].ID == "gems" {
			gt = &v.Tabs.Tabs[i]
		}
	}
	if gt == nil || gt.Grid || gt.Cap != 30 || len(gt.Places) != 1 || len(gt.Places[0].IDs) != 2 || gt.Places[0].Key != "gems" {
		t.Fatalf("gem tab %+v", gt)
	}
	if v.Tabs.Tabs[0].Cap != 0 || v.Tabs.Tabs[0].Places[0].Key != "" {
		t.Fatalf("a grid tab has no cap: %+v", v.Tabs.Tabs[0])
	}
}

func tabOf(s *vault.Store, id string) (vault.Tab, bool) {
	for _, t := range s.Tabs() {
		if t.ID == id {
			return t, true
		}
	}
	return vault.Tab{}, false
}
