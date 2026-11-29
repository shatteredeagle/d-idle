---
id: TASK-1320
title: 'vaultcubedrawer: vault page top bar and the Horadric Cube as a drawer beside the grid with drag in and out'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T20:12:00Z'
labels:
  - watch
  - feature
  - T1
milestone: m-5
dependencies: []
priority: medium
ordinal: 621000
card: "vaultcubedrawer"
branch: agent/vaultcubedrawer
lane: next
ship: on
evidence: "log line 'vault cube: put' / 'vault cube: take' on the canary; uishots vault-cube-open-1200 and -390"
wireframe: https://claude.ai/artifact/GehbBuxV1yKrB1BeJT4ZDe
owns:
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

User-approved wireframe (artifact in wireframe key). Build-specific: none (no class or skill in the change).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Top bar in the tab-bar row: Filter mount, + Shop, Cube (n) with chevron, Recipes while open; own row above the strip on phones
- [ ] #2 Cube is an in-flow 3x4 panel at the vault cell size: right of the grid (wide), below it (phone); never over vault cells; close caret on its header
- [ ] #3 Gear preview beside the grid, after the cube when open; the grid never moves; hover preview updates while dragging
- [ ] #4 Drag in from any tab, the All list and the Old vault; out to any tab; 0.6 s tab-label hover switches tabs; auto-scroll near edges; cube contents persist server-side with a cube version
- [ ] #5 Combine calls cube make; random rows answer The cube cannot do this one yet; reveal only when the cube is owned
- [ ] #6 Recipes extension point window.VaultRecipes.open(ctx), no-op if absent
- [ ] #7 Tests: backend fakes on two classes, stub-DOM layout at two widths, drag logic, uishots cube closed and open at 1200 and 390
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
