---
id: TASK-30900
title: 'decomp61: Sand Raider Fire Hit from the real entry, game.exe against d2d (to-hit rating, start and event split)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 30900000
card: "decomp61"
branch: agent/decomp61
lane: next
verified: offline
controls: "free: docs-only decomposition (emulator and scratch d2d program, no game run)"
result: "docs/research/decomp61-fire-hit-tohit-2026-12-10.md: from the think's entry (FUN_005dead0) the Fire Hit record is built at the swing start by the start function FUN_005cae40 and applied once at the event by FUN_005caf30; its to-hit rolls with the unit's A1 attack rating (roll before the S1 overlay), d2d with S1's: 30 of 30 Sand Raider cases differ before a one-line scratch change, 0 after; Jab (overlay first) and the hit's damage and elements equal d2d (38 of 38, 68 of 68); small PR candidate drafted, no fork branch built; bot note danger/generate.go averages the S1 column in; offline, not verified live"
owns:
  - "docs/research/decomp61-fire-hit-tohit-2026-12-10.md"
  - "tools/emu/d61_*"
  - "docs/research/data/decomp61-*"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit f307326e5 (Merge agent/decomp61: Merge branch 'main' into decomp61); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Act 2 desert fidelity docs left Fire Hit, Jab and Smite hits as the largest unmeasured Act 2 damage layer (decomp54 D3). Done when: the trace doc carries a V run of the Sand Raider's Fire Hit swing from the think's own entry on both sides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
