---
id: TASK-75710
title: 'pierceharness: pp_arrow records FUN_005adf10 return, re-run D-miss'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T20:24:00Z'
labels:
  - d2d
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69344000
card: "pierceharness"
no_milestone: "harness fix card for the lab lane, filed by pierceclose"
branch: agent/pierceclose
lane: next
verified: U
partial: true
partial_reason: "card filed for the lab lane, work not started"
result: 'not started: card only (filed from branch agent/pierceclose; the lab lane takes it)'
owns:
  - "tools/emu/pp_arrow.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/upstream/verifier-pierce-2026-12-23.md (branch agent/verifypp tip 37d8dc1cb2, NO-GO). pp_arrow.py contact() drops the return of e.call(0x5adf10, ...) and counts 0x620bb0 (a unit-room getter, 774 callers) as the missile death, so the game side printed dead=0 on every miss: 61.7k false diffs. game.exe ends a missed missile (FUN_005adf10 returns 2, caller 0x5adca9 then FUN_00555600). Done when the harness prints the return value and the re-run counts are recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pp_arrow.py records and prints the return value of FUN_005adf10 per contact (end = 2); 0x620bb0 is no longer counted as the death
- [ ] #2 fork copy tools/emu/pierce_miss.py fixed the same way and pushed to the private remote (the fork is outside this repo; cite the commit)
- [ ] #3 100k x 2 re-run of fid/pierce-miss-r1 parent and fix with the fixed harness; counts recorded with the reason for every diff
- [ ] #4 only if the diff is 0 for the right reason: candidate D-miss (parent lets a missed arrow with a pierce charge fly on, game.exe ends it) re-run 100k x 2; NO upstream PR before that
<!-- AC:END -->
