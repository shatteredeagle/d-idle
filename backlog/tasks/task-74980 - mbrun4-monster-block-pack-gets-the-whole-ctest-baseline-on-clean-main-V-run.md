---
id: TASK-74980
title: 'mbrun4: monster-block pack gets the whole-ctest baseline on clean main (V run)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T20:05:00Z'
updated_date: '2026-12-17T20:15:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68981000
card: "mbrun4"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun4
lane: now
verified: U
result: "whole ctest on clean main: 20 of 949 fail; on r3 (same tree as r4): 20 of 950 fail; the lists are identical, so none is ours (test_d2s gcc baseline, test_mpq stale file, 18 d2d app tests not built); V run, no live game"
evidence: "ninja -j6 -k 0 then ctest -j4 in the fork worktree on d4533c915 (nice 19, agentrun); sorted failing-test lists diffed identical; tools/preflight-local.sh"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: contract 'Nothing else moved'. Done when: pack updated from the V runs; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack section 14.2: whole ctest on main d4533c915 (949 tests, 20 fail) and r3/r4 (950, same 20 fail), identical lists, no failure ours
- [x] #2 still-open list updated: determinism hashes (lab card detmb) and the Act 2 unit run (L7)
<!-- AC:END -->
