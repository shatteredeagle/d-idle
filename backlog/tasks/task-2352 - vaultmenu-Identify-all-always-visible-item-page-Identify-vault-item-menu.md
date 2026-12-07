---
id: TASK-2352
title: 'vaultmenu: Identify all always visible, item-page Identify, vault item menu'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T23:05:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 2301000
card: "vaultmenu"
no_milestone: "owner report 2026-12-05 follow-up of the vault tabs"
branch: agent/vaultmenu
lane: next
verified: offline
result: "Identify all is always visible (greyed with the reason when gold reveals are off, N is 0, a free reveal is offered or an order runs); item page and a new vault item menu (right-click, menu key, Shift+F10, long press) share one entriesFor list with Identify. Verified by node stub-DOM tests and headless chrome screenshots at 1200 and 390 wide; NOT verified on a live kit."
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.css"
  - "internal/watch/testdata/vault_identall.mjs"
  - "docs/ui-design-system.md"
exclusive: []
contracts: []
evidence: "merged to origin/main in f6ed04875 (agent/vaultmenu); internal/watch/testdata/vault_identall.mjs (node stub-DOM test)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner report 2026-12-05: Identify all vanished from the vault page. Cause: identifyAllPlan returned show=false whenever gold reveals were off (knob loot.vaultRevealGold defaults to 0), N was 0, or a free method was offered; the page then hid the button. Done when: the button is always drawn for an acting viewer, greyed with a reason; the item page and a right-click / menu-key / long-press menu offer Identify.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Identify all always visible in the vault toolbar, greyed with the reason
- [x] #2 item page offers Identify for unidentified items only
- [x] #3 right-click / menu key / long press item menu on vault items
<!-- AC:END -->
