---
id: TASK-75708
title: 'verifypp: independent verifier for the pierce-miss candidate (TASK-75558)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T20:09:00Z'
updated_date: '2026-12-23T20:49:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: high
ordinal: 69344000
card: "verifypp"
no_milestone: "decomp lane, outside the milestones"
branch: agent/verifypp
lane: next
verified: U
result: 'NO-GO: claim refuted. game.exe ends a missile whose ToHit roll failed (FUN_005adf10 returns 2 at 0x5ae0c7; srvdo dispatcher 0x5adca9 removes on 2 via FUN_00555600); pp_arrow.py hooks the room getter 0x620bb0 as the death and drops the return value, so the 61.7k mismatches are a harness artefact. New candidate D-miss (a miss ends the missile even with charges). Offline, not verified live.'
evidence: 'capstone read of game.exe (FUN_005adf10, FUN_005ae1f0, dispatcher 0x5adc97, 0x620bb0, 0x555600); scratch pp_arrow.py copy printing the return of 0x5adf10 (miss -> 2, pierce pass -> 1, end -> 2); docs/upstream/verifier-pierce-2026-12-23.md'
owns:
  - "docs/upstream/verifier-pierce-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier pass required by upstream-pr.md before fid/pierce-miss-r1 can be posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Independent re-derivation of the claim from game.exe, GO or NO-GO against docs/contracts/upstream-pr.md
- [x] #2 What the live drill r5pierce must still prove is listed
<!-- AC:END -->
