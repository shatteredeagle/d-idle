---
id: TASK-28412
title: 'decomp61d: second independent verification of the Sand Raider Fire Hit per-swing to-hit fix'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 28412000
card: "decomp61d"
branch: agent/decomp61d
lane: next
verified: U
controls: "free: docs only; reads the private fork branch didle/sandraider-firehit, never changes or posts it"
result: "TBD"
owns:
  - "docs/research/decomp61d-fire-hit-verify2-2026-12-10.md"
  - "docs/research/data/decomp61d-*"
  - "docs/research/data/d61d_*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61c built the per-swing Fire Hit fix (fork branch didle/sandraider-firehit 7a6560d34) and the brief requires a second independent verification before the owner is offered an upstream PR. Done when: an own game.exe rating reader, the block case, rebuilt line and fix with tests, the ai.cpp flag plumbing, upstream drift, rebase and PR text are checked, with a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 own game.exe reader (different hook points, think's preceding call) over rows 1 to 10, three difficulties, all hit patterns, plus re-cast, back-to-back and two-unit runs
- [ ] #2 block case with a natural block chance (no hook on FUN_00622720)
- [ ] #3 line and fix rebuilt in separate build dirs; named tests and a broader ctest run; test_s1_strike aborts on the old rules
- [ ] #4 ai.cpp plumbing read and exercised by a world tick; upstream drift, rebase and PR text checked; verdict in the doc
<!-- AC:END -->
