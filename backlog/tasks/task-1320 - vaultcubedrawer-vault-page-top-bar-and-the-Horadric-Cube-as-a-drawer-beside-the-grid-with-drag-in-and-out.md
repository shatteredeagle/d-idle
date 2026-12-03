---
id: TASK-1320
title: >-
  vaultcubedrawer: vault page top bar and the Horadric Cube as a drawer beside
  the grid with drag in and out
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T20:12:00Z'
updated_date: '2026-11-29T22:14:00Z'
labels:
  - watch
  - feature
  - T1
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 621000
card: "vaultcubedrawer"
branch: agent/vaultcubedrawer
lane: next
ship: on
evidence: "log line 'vault cube: put' / 'vault cube: take' on the canary; uishots vault-cube-open-1200 and -390"
result: "Built, NOT verified live (offline: stub DOM, fakes, headless shots). Tests: go test -p 1 -short ./internal/vaultcube ./internal/watch ./tools/uishots ./cmd/d2bot (slots put/move/take/stale/overlap/outside/full/footprint/restart on sorceress, necromancer, paladin, barbarian heroes; API put/take; TestVaultCubeUIJS: vault.js + vault-cube.js at 1200 and 390, top bar, in-flow cube, preview, drag in and out with POST bodies, 0.6 s tab hold, edge scroll, Combine cannot_yet, book hook). Shots docs/ui/vault-cube/ (headless Chrome, uishots tabs-cube and tabs-cube-open). Deviations: a record in the cube keeps its vault cell (drawn dimmed in the cube; freeing it needs a cube pseudo-tab in internal/vault); the Old vault refuses a drop from the cube (contract: remove-only); the filter on/off button and Save-at-top belong to the filter agent (mount data-ctl=filter); touch drag from list rows not added. Rebased on vaultrecipes and vaultfilterbase: both Recipes buttons import /watch/vault-recipes.js on first press and call window.VaultRecipes.open (lazy, so the page asset budget only rose to 110,000 for the drawer itself). Build-specific: none."
wireframe: https://claude.ai/artifact/GehbBuxV1yKrB1BeJT4ZDe
owns:
  - "docs/ui/vault-cube/"
  - "internal/watch/web/vault.html"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault-cube.js"
  - "internal/watch/web/vault.js"
  - "internal/vaultcube/"
  - "internal/watch/vaultcubeapi.go"
  - "internal/watch/vaultcubeapi_test.go"
  - "internal/watch/vaultcubeui.go"
  - "internal/watch/vaultcubeui_test.go"
  - "internal/watch/testdata/vault_cube.mjs"
  - "internal/watch/testdata/vault_cubelayout.mjs"
  - "internal/watch/web/vault.json"
  - "tools/uishots/"
  - "docs/vault.md"
  - "internal/watch/assetbudget_test.go"
  - "docs/ui-design-system.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

User-approved wireframe (artifact in wireframe key). Build-specific: none (no class or skill in the change).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Top bar in the tab-bar row: Filter mount, + Shop, Cube (n) with chevron, Recipes while open; own row above the strip on phones
- [x] #2 Cube is an in-flow 3x4 panel at the vault cell size: right of the grid (wide), below it (phone); never over vault cells; close caret on its header
- [x] #3 Gear preview beside the grid, after the cube when open; the grid never moves; hover preview updates while dragging
- [x] #4 Drag in from any tab, the All list and the Old vault; out to any tab; 0.6 s tab-label hover switches tabs; auto-scroll near edges; cube contents persist server-side with a cube version
- [x] #5 Combine calls cube make; random rows answer The cube cannot do this one yet; reveal only when the cube is owned
- [x] #6 Recipes extension point window.VaultRecipes.open(ctx), no-op if absent
- [x] #7 Tests: backend fakes on two classes, stub-DOM layout at two widths, drag logic, uishots cube closed and open at 1200 and 390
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
