---
id: TASK-28170
title: 'decomp58: Duriel Holy Freeze aura level, game.exe 1/4/8 against d2d 5/5/6'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:00:00Z'
updated_date: '2026-12-10T15:20:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 28170000
card: "decomp58"
branch: agent/decomp58
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d program, no game run)"
result: "docs/research/decomp58-duriel-holy-freeze-level-2026-12-10.md: Duriel's Holy Freeze calc values equal game.exe vs d2d on 75 of 75 (V run); the aura LEVEL differs: game.exe 1 / 4 / 8 (unit skill level, FUN_005701b0 run), d2d 5 / 5 / 6 (ai.cpp:1740 uses aip1); slow -30/-40/-46 vs -42/-42/-44, reach 6/9/13 vs 10/10/11; no existing differential so no PR candidate; bot note B1 (act2.go:112); offline, not verified live"
owns:
  - "docs/research/decomp58-duriel-holy-freeze-level-2026-12-10.md"
  - "tools/emu/d58_*"
  - "docs/research/data/decomp58-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit a9f7078cf (Merge agent/decomp58: Merge branch 'main' into decomp58); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: D6 of the Act 2 boss fidelity list (Duriel's Holy Freeze) was read only. Done when: the trace doc carries a V run of the calc values and the aura level on both sides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
