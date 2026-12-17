---
id: TASK-31740
title: 'decomp61c: Sand Raider Fire Hit per-swing A1 then S1 rating, fork fix and three-roll differential against game.exe'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 31740000
card: "decomp61c"
branch: agent/decomp61c
lane: next
verified: offline
controls: "free: docs and emulator tools; the fix lives in the private d2d fork (branch didle/sandraider-firehit, never posted)"
result: "docs/research/decomp61c-fire-hit-fix-2026-12-10.md: Fire Hit per-swing rule built in the private fork (branch didle/sandraider-firehit 7a6560d34: A1 rating until a roll of the swing hits, then S1; flag cleared at mode start) and checked against game.exe rolls for Sand Raiders 1 to 10, 150 forced-pattern swings, 390 applied rolls: unfixed line 240 differ, the one-liner 150, the fix 0; a blocked roll does not set the hit bit (V run, block forced by one hook); test_s1_strike now asserts and aborts on the old rules; draft text updated, second verification still needed; offline, not verified live"
owns:
  - "docs/research/decomp61c-fire-hit-fix-2026-12-10.md"
  - "docs/upstream/drafts/sandraider-fire-hit.md"
  - "tools/emu/d61c_*"
  - "docs/research/data/decomp61c-*"
exclusive:
  - "fork-branch:didle/sandraider-firehit"
contracts: []
evidence: "merged on origin/main, commit c35f8ec71 (Merge agent/decomp61c: Merge branch 'main' into decomp61c); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp61b verified the Fire Hit to-hit deviation with changes: the first roll of a swing uses A1's rating, rolls after a landed hit use S1's (Sand Raiders 6 to 10 roll three times). Done when: the per-swing fix is built in the fork, test_s1_strike really asserts, the differential compares all three flurry rolls of rows 1 to 10 with game.exe, and the blocked-roll question is settled by a run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork branch with the per-swing flag, test_s1_strike asserting both rules
- [x] #2 differential over rows 1 to 10, three flurry rolls, before and after
- [x] #3 blocked-roll question settled by a run
- [x] #4 trace doc and updated draft text
<!-- AC:END -->
