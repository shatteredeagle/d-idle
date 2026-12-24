---
id: TASK-75714
title: 'verifyd4: independent verifier for the timedstate D4 candidate (TASK-75555)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T02:04:00Z'
updated_date: '2026-12-24T03:22:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: high
ordinal: 69346000
card: "verifyd4"
no_milestone: "decomp lane, outside the milestones"
branch: agent/verifyd4
lane: next
verified: U
result: 'INCOMPLETE, not refuted: no harness artefact (the dropped put return is harmless; the end sweep FUN_00627460 needs node bit 2, set only for length != 0, so end 0 = no end); C5 V for the timed sweep, flag-4 and death sweeps, group/remhit/curable/skill-state removers and every 0x1b site, U for about 8 unclassified removers and indirect calls; gate 2 passes if the claim is narrowed, gate 4 (d2ddet hashes, 6 exit-77 tests) still open. Offline, not verified live.'
evidence: 'capstone read of game.exe (FUN_0056e970, FUN_005d8570, FUN_005c35c0, FUN_00627460, FUN_006272e0, FUN_00627540, FUN_00626c00 callers, FUN_0056c740, FUN_00578c20, FUN_005d6410) and call xrefs over the full sweep; fork f92130072 strike.cpp, test_state_length.cpp, skills.cpp run_calc; MPQ States.txt/Skills.txt; docs/upstream/verifier-timedstate-d4-2026-12-23.md'
owns:
  - "docs/upstream/verifier-timedstate-d4-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier pass required by upstream-pr.md before fid/timedstate-d4-r1 can be posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gate 2 re-derived from game.exe (put, wrapper, Taunt do, every path that ends a state node)
- [x] #2 Refutation attempts recorded; verdict GO / NO-GO / INCOMPLETE against docs/contracts/upstream-pr.md with what remains
<!-- AC:END -->
