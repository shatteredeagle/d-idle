---
id: TASK-1612
title: 'navsweep2: Outer Cloister west gap door, Andariel route sweep 2'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T05:52:00Z'
labels:
  - bot
  - bot-fix
milestone: m-16
dependencies: []
priority: high
ordinal: 730000
card: "navsweep2"
branch: agent/navsweep2
lane: next
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/exit.go"
  - "internal/nav/navdump.go"
  - "internal/nav/seed207_test.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/testdata/seed207/"
  - "docs/probes/nav-sweep-2-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The raw d2d replies at the Outer Cloister west gap are recorded and the cause named
- [ ] #2 A replay test fails without the fix and passes with it; no seed literal in the fix
- [ ] #3 Seeds 204, 207, 216, 224 re-run live after the fix
- [ ] #4 Sweep finished for 228, 230-259 with the first failing step per seed
- [ ] #5 Class 2 (walking out did not change the level at the Inner Cloister, seed 223) checked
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
