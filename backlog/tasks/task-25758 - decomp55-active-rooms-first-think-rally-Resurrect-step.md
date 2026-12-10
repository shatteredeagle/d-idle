---
id: TASK-25758
title: 'decomp55: active rooms, first think, rally, Resurrect step'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T20:48:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 25628000
card: "decomp55"
branch: agent/decomp55
lane: next
verified: U
controls: "free: docs-only decomposition (emulator and scratch d2d tests, no game run)"
result: "docs/research/decomp55-active-rooms-first-think-2026-12-09.md: active rooms V read+V run (store/remake 2,338 of 2,338; d2d thinks a superset, 0 of 896,000 spots inside 7 tiles differ); first think game +15/14/13 (14,464 units) vs d2d frame 1 (D2); Resurrect do lands in 269 of 269 real rooms up to 557 subtiles, S1 +32 and command kept vs d2d NU/command reset (D4); shaman reach already fixed at upstream main (0 of 3,848); no PR candidate; offline, not verified live"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp55-active-rooms-first-think-2026-12-09.md"
  - "tools/emu/dp55_*"
  - "docs/research/data/decomp55-*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp49 left the active-room rule, the first think and the Resurrect do unverified. Done when: the trace doc answers them with V run tags and a d2d side at upstream main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with V run and U tags
<!-- AC:END -->
