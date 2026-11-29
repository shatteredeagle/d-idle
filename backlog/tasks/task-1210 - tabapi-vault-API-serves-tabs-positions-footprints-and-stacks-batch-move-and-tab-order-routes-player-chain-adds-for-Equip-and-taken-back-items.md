---
id: TASK-1210
title: 'tabapi: vault API serves tabs, positions, footprints and stacks; batch move and tab order routes; player-chain adds for Equip and taken-back items'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T05:34:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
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
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 8 of docs/design/vault-tabs-2026-11-28.md section 14. Done when the acceptance criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GET /api/vault with loot.vaultTabs 0 is byte-identical to today (golden)
- [ ] #2 GET /api/vault with the knob on carries tabs, positions, footprints and stacks; no filter or usability hint
- [ ] #3 POST /api/vault/move: batch all-or-none, version-checked, typed errors stale/overlap/unknown_tab/outside/tab_full/shelf
- [ ] #4 POST /api/vault/tabs: order and rename
- [ ] #5 Equip and taken-back items enter by the player chain (claimers, main, plain, any grid tab, shelf); two item kinds tested
- [ ] #6 Live: page drag on a sandbox with loot.vaultTabs 1 (needs card 9)
<!-- AC:END -->
