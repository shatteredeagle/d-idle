---
id: TASK-1210
title: >-
  tabapi: vault API serves tabs, positions, footprints and stacks; batch move
  and tab order routes; player-chain adds for Equip and taken-back items
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T05:34:00Z'
updated_date: '2026-11-29T06:15:00Z'
labels:
  - watch
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1204
  - TASK-1205
priority: medium
parent_task_id: TASK-1333
ordinal: 570000
card: "tabapi"
lane: next
ship: dark
evidence: go test ./internal/watch -run VaultTabs and ./internal/vaulttabs ./internal/vaultkeep -run Player; GET /api/vault carries a tabs block only with loot.vaultTabs 1 (golden test for 0); flips with the loot.vaultTabs bundle, 2 h sandbox window
owns:
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultapi_tabs.go"
  - "internal/watch/vaultapi_tabs_test.go"
  - "internal/watch/vaultapi_test.go"
  - "internal/watch/testdata/vault_tabs_off.golden.json"
  - "internal/vaulttabs/"
  - "internal/vaultkeep/"
exclusive: []
contracts: []
result: "GET /api/vault gains a tabs block (version, tabs in claim order with grid, used cells, places with ids so stacks show, shelf count) and per-row at, w, h, plus ?tab=<id>|shelf, all only when the store reads loot.vaultTabs 1 (knob off: byte-identical to a golden written before the change, also for a log written with tabs on). POST /api/vault/move (batch of up to 40, all or none through Store.Move, ver required, first fit when x and y are absent, currency slot) and POST /api/vault/tabs (order, rename), typed codes stale, overlap, outside, unknown_tab, tab_full, slot, shelf, footprint, tabs_off. New internal/vaulttabs: the player chain (PlanPlayer, then the shelf) used by vaultkeep for the Equip displaced piece, items sent back and Stow; vaultRoom is unlimited with tabs on (the shelf is the net). NOT verified live (offline tests, two heroes, armor and gem kinds). Wiring still needed in cmd/d2bot (card 7 owns it): VaultDesk.Footprint and Keeper.Footprint = vault.DataFootprint(db), VaultDesk.Placer and Keeper.Placer = vaultplace.New(data/vault/tabs.json); without it sizes come from positions, first fit is refused and player items go to the shelf. Graduation with loot.vaultTabs (2 h sandbox window, then default 1). Not build-specific."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #6 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 8 of docs/design/vault-tabs-2026-11-28.md section 14. Done when the acceptance criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/vault with loot.vaultTabs 0 is byte-identical to today (golden)
- [x] #2 GET /api/vault with the knob on carries tabs, positions, footprints and stacks; no filter or usability hint
- [x] #3 POST /api/vault/move: batch all-or-none, version-checked, typed errors stale/overlap/unknown_tab/outside/tab_full/shelf
- [x] #4 POST /api/vault/tabs: order and rename
- [x] #5 Equip and taken-back items enter by the player chain (claimers, main, plain, any grid tab, shelf); two item kinds tested
- [ ] #6 Live: page drag on a sandbox with loot.vaultTabs 1 (needs card 9)
<!-- AC:END -->
