---
id: TASK-25735
title: >-
  decomp51: d2d side of the Fallen Shaman raise reach (harness on real
  monster_update) vs game.exe
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T15:59:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - oracle
milestone: m-18
dependencies: []
priority: medium
ordinal: 25616000
card: "decomp51"
branch: agent/dp51
lane: next
verified: U
result: "docs/research/decomp51-shaman-raise-d2d-harness.md: d2d side of the Fallen Shaman raise reach V run on the real monster_update (scratch fork copy): d2d equals dx^2+dy^2<=aip4^2 in 3,848 of 3,848, differs from game.exe in 3,260 (3,256 of 3,844 grid + 4 far); one-line near_distance patch (text only) gives 0 differ; shaman packs Cold Plains 24.5 and Stony Field 3.5 per seed, none in Blood Moor (V run); PR candidate pending d2-reviewer; offline, not verified live"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp51-shaman-raise-d2d-harness.md"
  - "tools/emu/dp51_game_oracle.py"
  - "tools/emu/dp51_d2d_raise.py"
  - "docs/research/data/decomp51-game-grid.txt"
  - "docs/research/data/decomp51-d2d-run.txt"
  - "docs/research/data/decomp51-act1-pop.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2d reach measured with real d2d code on the dp49 E4 grid
- [x] #2 decomp51 doc with draft patch text
<!-- AC:END -->
