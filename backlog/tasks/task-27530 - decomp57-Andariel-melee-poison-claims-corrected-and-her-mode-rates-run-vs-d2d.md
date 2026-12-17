---
id: TASK-27530
title: 'decomp57: Andariel melee poison claims corrected, her mode rates run vs d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:30:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 27530000
card: "decomp57"
branch: agent/decomp57
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d test, no game run)"
result: "docs/research/decomp57-andariel-poison-and-modes-2026-12-10.md: the wrong x16 melee poison claims corrected in six boss docs (decomp56 values, and the reversed 'melee cuts a bolt poison' claim); Andariel's 7 mode rows x 81 stat cases: game.exe FUN_00623f50 equals d2d on 567 of 567 (V run); no deviation, no PR candidate; bot notes B1 to B4; offline, not verified live"
owns:
  - "docs/research/decomp57-andariel-poison-and-modes-2026-12-10.md"
  - "tools/emu/d57_*"
  - "docs/research/data/decomp57-*"
  - "docs/research/boss-fidelity-static-2026-12-04.md"
  - "docs/research/boss-fidelity-2026-12-04.md"
  - "docs/research/boss1-trace.md"
  - "docs/research/fidelity-matrix.md"
  - "docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md"
  - "docs/research/priorart/engine-knowledge-2026-12-05.md"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit ae4afade5 (Merge agent/decomp57: Merge branch 'main' into decomp57); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp56 showed the Andariel melee poison in the boss docs is wrong by x16 and left the mode-rate differential of boss-fidelity-static R1 unrun. Done when: the docs carry the corrected numbers and the trace doc has the V run result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
