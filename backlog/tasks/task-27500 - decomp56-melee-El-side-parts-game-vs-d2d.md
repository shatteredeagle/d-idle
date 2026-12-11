---
id: TASK-27500
title: 'decomp56: melee El side parts (Andariel poison), game.exe vs d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 27500000
card: "decomp56"
branch: agent/decomp56
lane: next
verified: U
controls: "free: docs-only decomposition (emulator, scratch d2d build, no game run)"
evidence: "tools/emu/d56_el_run.sh game/cmp on the worker host: 996 overlays, 640 equal, 46 differ (36 = D1); data in docs/research/data/decomp56-*"
result: "docs/research/decomp56-melee-el-side-parts-2026-12-10.md: El1..3 values are percent of MonLvl L-DM (V run, 996 overlays of game.exe FUN_005a4f50); Andariel melee poison Normal = 20/256 per frame x 60 frames = 4.7 life, not 77 (earlier read corrected); d2d upstream main equal on 640 of 640 comparable cases; D1 El2/El3 use El1 numbers in game.exe (36 cases, no Normal Act 1/2 row); no PR candidate; offline, not verified live"
owns:
  - "docs/research/decomp56-melee-el-side-parts-2026-12-10.md"
  - "tools/emu/d56_*"
  - "docs/research/data/decomp56-*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the El1..3 side part of a monster swing (Andariel melee poison, Act 2 rows) was read but never run (act2 d-bosses D3, boss-fidelity E8). Done when: the trace doc answers it with V run tags against d2d at upstream main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
