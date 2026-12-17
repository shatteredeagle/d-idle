---
id: TASK-29800
title: 'decomp60: re-audit of decomp56 and decomp57 from the real entry, Summoner carried spells game.exe against d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:00:00Z'
updated_date: '2026-12-10T17:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 29800000
card: "decomp60"
branch: agent/decomp60
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d program, no game run)"
result: "docs/research/decomp60-summoner-skills-2026-12-10.md: decomp56 re-run from the real mode entry (FUN_005dead0 -> FUN_005a7c20): 996 of 996 same, no banner; decomp57 rates re-run on a real Andariel: 33 of 33 equal for NU, GH, A1, SC, WL and SQ (sequence skill) not entered (U); Summoner Fire Ball, Glacial Spike, Frost Nova from the think's own start plus the event runner: level and element pair equal d2d in 9 of 9 (floor), 4 of 9 exact (d2d truncates the .5 of the 256ths, about 0.5 points a hit); no PR candidate; bot notes B1 to B4 (act2.go Summoner life comment, hazards, resists); offline, not verified live"
owns:
  - "docs/research/decomp60-summoner-skills-2026-12-10.md"
  - "tools/emu/d60_*"
  - "docs/research/data/decomp60-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit d02c018b6 (Merge agent/decomp60: Merge branch 'main' into decomp60); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the decomp58 lesson (an oracle that starts at a callee and skips the caller's earlier calls) may apply to decomp56 and decomp57; the Summoner's spell damage (D5 of the Act 2 boss fidelity list) was never compared. Done when: the trace doc re-audits both claims from the real entry and carries a V run of the Summoner's three spells on both sides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
