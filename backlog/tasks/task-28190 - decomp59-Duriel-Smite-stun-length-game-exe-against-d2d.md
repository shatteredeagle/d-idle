---
id: TASK-28190
title: 'decomp59: Duriel Smite stun length, game.exe against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T16:00:00Z'
updated_date: '2026-12-10T16:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 28190000
card: "decomp59"
branch: agent/decomp59
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d program, no game run)"
result: "docs/research/decomp59-duriel-smite-stun-2026-12-10.md: a monster's Smite stun record (FUN_005ce9f0 run natively, 17 Smite carriers x 3 difficulties) equals d2d on 51 of 51 unit-level cases (Duriel 45 / 60 / 80 frames); the El stun is not added; one latent rule difference (d2d max, game.exe replace) only at Smite levels 1 to 3, none in the data; no PR candidate; bot note B1 (act2.go Duriel has no stun handling); stun on a player unit V read only; offline, not verified live"
owns:
  - "docs/research/decomp59-duriel-smite-stun-2026-12-10.md"
  - "tools/emu/d59_*"
  - "docs/research/data/decomp59-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 4abc11090 (Merge agent/decomp59: Merge branch 'main' into decomp59); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: D7 of the Act 2 boss fidelity list (Duriel's stun on the hero) was read only. Done when: the trace doc carries a V run of the Smite stun record on both sides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
