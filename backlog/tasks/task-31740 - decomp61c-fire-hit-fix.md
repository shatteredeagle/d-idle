---
id: TASK-31740
title: 'decomp61c: Sand Raider Fire Hit per-swing A1 then S1 rating, fork fix and three-roll differential against game.exe'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 31740000
card: "decomp61c"
branch: agent/decomp61c
lane: next
verified: U
controls: "free: docs and emulator tools; the fix lives in the private d2d fork (branch didle/sandraider-firehit, never posted)"
result: "pending"
owns:
  - "docs/research/decomp61c-fire-hit-fix-2026-12-10.md"
  - "docs/upstream/drafts/sandraider-fire-hit.md"
  - "tools/emu/d61c_*"
  - "docs/research/data/decomp61c-*"
exclusive:
  - "fork-branch:didle/sandraider-firehit"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61b verified the Fire Hit to-hit deviation with changes: the first roll of a swing uses A1's rating, rolls after a landed hit use S1's (Sand Raiders 6 to 10 roll three times). Done when: the per-swing fix is built in the fork, test_s1_strike really asserts, the differential compares all three flurry rolls of rows 1 to 10 with game.exe, and the blocked-roll question is settled by a run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 fork branch with the per-swing flag, test_s1_strike asserting both rules
- [ ] #2 differential over rows 1 to 10, three flurry rolls, before and after
- [ ] #3 blocked-roll question settled by a run
- [ ] #4 trace doc and updated draft text
<!-- AC:END -->
