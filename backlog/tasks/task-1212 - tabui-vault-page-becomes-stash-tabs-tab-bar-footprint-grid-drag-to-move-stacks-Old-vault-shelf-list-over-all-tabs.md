---
id: TASK-1212
title: >-
  tabui: vault page becomes stash tabs (tab bar, footprint grid, drag to move,
  stacks, Old vault shelf, list over all tabs)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T06:00:00Z'
updated_date: '2026-11-29T06:31:00Z'
labels:
  - watch
  - feature
  - dark
milestone: m-5
dependencies:
  - TASK-1210
priority: medium
parent_task_id: TASK-1333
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
  - "internal/watch/assetbudget_test.go"
  - "docs/ui-design-system.md"
exclusive: []
contracts: []
result: "The Vault page follows the tabs block of GET /api/vault (card tabapi): a tab bar in the player's order (used/cells, a full tab says full in text, Tab n named from the id, All tabs, Old vault (N) while the shelf holds anything), a grid tab drawn whole at its footprint (8 by 12 square cells of at least 44 px, an item spans w by h, the game's picture via the existing cell, a stack drawn once with a count badge, search-excluded places drawn dim), pointer drag with a green/red drop preview (the server decides), drop on a tab label = first fit, Shift takes one unit off a stack, keyboard M/arrows/Enter/Escape, Move to tab on the item card (the shelf's way out), tab reorder by dragging a label or Alt+Left/Right (POST /api/vault/tabs). Every move is POST /api/vault/move with ver; refusals show the vault.json text per code (overlap, outside, tab_full, stale, slot, shelf, unknown_tab, footprint, ...) with the item size. With tabs on the count meter, the count banner and the Ether capacity buttons are hidden (cells, not a count). No tabs block: today's page (stub-DOM test). No shop, affinity, filter, reveal, currency-slot view or hints from vault contents (currency tabs show as the list). Proof, synthetic (ADR 0031): go test ./internal/watch -run VaultTabsUI (helpers and the page in a stub DOM, knob off and on); a headless Chromium click run against a fake /api/vault (scratch script, not committed) passed 21 checks: drag of a 1x3 sword to a free cell moved it on the server, drag of 2x2 gloves onto the armor got overlap and the toast said 'That place is taken: drop the 2 by 2 item ...', drop on the full tab label said 'That tab has no room for a 2 by 2 item.', keyboard move, tab switch, All tabs list, shelf item moved by Move to tab, label reorder, 360x640 with 44.3 px cells and no sideways scroll; ten screenshots looked at (not committed). Asset budget of the Vault page raised 74,000 to 86,000 gzip bytes (80,329 measured). NOT verified live. Not build-specific (no class or skill data)."
knob:
  - "loot.vaultTabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Card 9 of docs/design/vault-tabs-2026-11-28.md section 14 (UI: section 12). Done when the acceptance criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With no tabs block in GET /api/vault (loot.vaultTabs 0) the page is today's page unchanged
- [x] #2 Tab bar in the player's order with used/cells, a full tab named in text, All tabs (list) and Old vault (N) while the shelf holds anything
- [x] #3 Grid tabs draw items at their footprint (w by h cells) with the game's picture; stacks show a count badge (up to 5)
- [x] #4 Drag (pointer and keyboard) moves an item or a stack: POST /api/vault/move with ver, all or none; a drop on a tab label is first fit; typed refusals (overlap, outside, tab_full, stale, ...) are shown in plain words
- [x] #5 Old vault shelf is the old page (remove-only, Move to a tab); list view covers all tabs
- [x] #6 No hints from vault contents (no usable markers, no would-be-skipped counts); no shop, filter or reveal UI
- [x] #7 Headless-browser proof: free-cell drag, overlap refusal, tab switch, list view (screenshots described in result)
<!-- AC:END -->
