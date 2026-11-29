---
id: TASK-1212
title: 'tabui: vault page becomes stash tabs (tab bar, footprint grid, drag to move, stacks, Old vault shelf, list over all tabs)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T06:00:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 570000
card: "tabui"
lane: next
ship: dark
evidence: "go test ./internal/watch -run 'VaultTabsUI|VaultLogic|VaultPage' (node: grid geometry, fit, move body, typed refusal texts); headless Chromium click run against a fake /api/vault (drag to a free cell moves, drag onto an item shows the overlap refusal, tab switch, list view); the page follows the tabs block, so it flips with the loot.vaultTabs bundle (2 h sandbox window)"
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault.json"
  - "internal/watch/vaulttabsui_test.go"
  - "internal/watch/testdata/vault_tabs.mjs"
exclusive: []
contracts: []
knob:
  - "loot.vaultTabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Card 9 of docs/design/vault-tabs-2026-11-28.md section 14 (UI: section 12). Done when the acceptance criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 With no tabs block in GET /api/vault (loot.vaultTabs 0) the page is today's page unchanged
- [ ] #2 Tab bar in the player's order with used/cells, a full tab named in text, All tabs (list) and Old vault (N) while the shelf holds anything
- [ ] #3 Grid tabs draw items at their footprint (w by h cells) with the game's picture; stacks show a count badge (up to 5)
- [ ] #4 Drag (pointer and keyboard) moves an item or a stack: POST /api/vault/move with ver, all or none; a drop on a tab label is first fit; typed refusals (overlap, outside, tab_full, stale, ...) are shown in plain words
- [ ] #5 Old vault shelf is the old page (remove-only, Move to a tab); list view covers all tabs
- [ ] #6 No hints from vault contents (no usable markers, no would-be-skipped counts); no shop, filter or reveal UI
- [ ] #7 Headless-browser proof: free-cell drag, overlap refusal, tab switch, list view (screenshots described in result)
<!-- AC:END -->
