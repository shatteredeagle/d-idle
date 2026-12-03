---
id: TASK-1179
title: >-
  itemgen-gaps: d2d fork item generator vs game.exe 1.14d for random cube
  recipes (gap list, equality test, fix cards)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:09:00Z'
updated_date: '2026-11-29T01:31:00Z'
labels:
  - docs
  - research
milestone: m-7
dependencies: []
priority: high
ordinal: 559000
card: "itemgen-gaps"
lane: now
ship: on
evidence: "docs-only research: no code path changes; the doc cites fork commit bf7671a78 (on the private remote) and game data read at runtime"
owns:
  - "docs/research/d2d-item-generator-gaps-2026-11-28.md"
exclusive: []
contracts: []
result: "docs/research/d2d-item-generator-gaps-2026-11-28.md: fork rare roll (all rares, not only cube), crafted, forced affixes, base upgrades, socket recipes and cube creation flags differ from game.exe; emulator oracle (bit-exact, else chi-square N=20000 per cell) and 9 fix cards (G0a, G5, G1, G4 can start now). Docs only, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer: lootspec (TASK-1171, UI cube random recipes) and the fork fix cards this doc proposes.

User decision 2026-11-28: vanilla statistical correctness is the baseline; fork gaps versus game.exe must be fixed before deliberate deviations. Done when the doc lists the gaps, the equality test and the fix cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gap list per random recipe class, source-referenced and tagged V/S/U
- [x] #2 Verification method with sample size, test statistic and lab-time estimate
- [x] #3 Fix plan as cards with sizes, order and what can start now
- [x] #4 Checks clean: contracts, backlog, leakcheck, ownscheck
<!-- AC:END -->
