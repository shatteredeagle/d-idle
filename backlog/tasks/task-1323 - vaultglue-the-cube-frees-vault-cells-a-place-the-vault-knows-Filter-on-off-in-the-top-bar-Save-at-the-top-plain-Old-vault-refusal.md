---
id: TASK-1323
title: >-
  vaultglue: the cube frees vault cells (a place the vault knows), Filter on/off
  in the top bar, Save at the top, plain Old vault refusal
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T21:54:00Z'
updated_date: '2026-11-29T23:02:00Z'
labels:
  - watch
  - feature
  - T1
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 622000
card: "vaultglue"
branch: agent/vaultglue
lane: next
ship: on
evidence: "log line 'vault cube: put ... at' then 'vault cube: take ... to <tab>' on the canary; uishots vaultglue-tabs-cube-open-1200 and -390"
result: "Built, NOT verified live (offline: store and desk tests, stub DOM). Tests: go test -p 1 -short ./internal/vault (TestCubeFreesTheVaultCell, TestCubeIDIsReserved, TestCubeKeepAndTwins on sorceress and paladin heroes) ./internal/vaultcube (put frees the tab cell, take to the player chain, take with no room to the shelf, results into the cube, a result past a full cube to the main tab; sorceress, necromancer, paladin, barbarian) ./internal/watch (TestVaultCubeUIJS: no ghost cell, drag-out is one vault move, one Filter on button in the top bar; TestVaultFilterUIJS: Save above the switch) ./tools/uishots ./cmd/d2bot. Interface: vault.CubeTab pseudo-tab (3 by 4, no stacks, not in Tabs()); a move to the shelf is taken only out of the cube; cube cver is a fingerprint of the contents; Order.Where cube. Shots docs/ui/vault-cube/ (headless Chrome, uishots tabs-cube and tabs-cube-open at 1200 and 390: Filter on in the top bar, freed Main cells, no ghost). Build-specific: none."
wireframe: https://claude.ai/artifact/GehbBuxV1yKrB1BeJT4ZDe
owns:
  - "internal/vault/"
  - "internal/vaultcube/"
  - "docs/contracts/vault-tabs.md"
  - "internal/watch/vaultapi_tabs.go"
  - "internal/watch/web/vault-cube.js"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault-shop.js"
  - "internal/watch/web/vault-filter.js"
  - "internal/watch/testdata/vault_cube.mjs"
  - "internal/watch/testdata/vault_filter.mjs"
  - "internal/watch/vaultcubeui_test.go"
  - "tools/uishots/"
  - "docs/ui/vault-cube/"
  - "docs/vault.md"
  - "internal/watch/assetbudget_test.go"
  - "docs/ui-design-system.md"
exclusive: []
contracts:
  - "docs/contracts/vault-tabs.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

User decisions 2026-11-29 (brief): (a) cube items free their vault cell, (b) Filter on/off in the top bar and Save at the top, (c) plain Old vault refusal. Stacked on vaultcubedrawer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Items put in the cube free their vault cell: internal/vault knows the cube (pseudo-tab cube, 3 by 4, no stacks, not a tab), take or drag-out returns the item to a free place (player chain, else the shelf); tests on two classes
- [x] #2 Combine results go to the first free cube cells, past them through the player chain; refusals typed
- [x] #3 Twin safety: the cube position is vault-side only (keep of a cube record, twins keep one hash)
- [x] #4 The page draws no dimmed ghost cell for cube items; a drag out of the cube is one vault move
- [x] #5 Filter on/off button in the pinned top bar; the filter panel's Save at the top
- [x] #6 Old vault drop refusal reads: Items on the Old vault shelf can only be moved to a tab
- [x] #7 Contract vault-tabs updated (the cube is a place the vault knows); uishots shots refreshed
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
