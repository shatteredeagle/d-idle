---
id: TASK-27650
title: 'decomp58c: verify Duriel Holy Freeze level PR candidate'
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
ordinal: 27650000
card: "decomp58c"
branch: agent/decomp58c
lane: next
verified: offline
controls: "free: docs only; emulator run of game.exe code and a fork unit test, no game run"
result: "NOT VERIFIED: game.exe's Duriel think FUN_005f67b0 sets Holy Freeze to aip1 via FUN_0056deb0 before FUN_005701b0, so the level is 5/5/6 (V run under the emulator), equal to d2d today; the proposed 1/4/8 fix would add a deviation. decomp58 oracle skipped that call. Do not post; retire didle/duriel-hf-level. Offline, not verified live."
owns:
  - "docs/research/decomp58c-duriel-hf-verify-2026-12-10.md"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 2c7b27887 (Merge agent/decomp58c: Merge branch 'main' into decomp58c); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: every upstream PR needs an independent adversarial check. Done when: the decomp58/58b claim is re-derived from game.exe's own code and a verdict with commands is in the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 game.exe side re-derived independently (think disassembly plus emulator run) for the three difficulties
- [x] #2 verdict doc with evidence, side effects, rebase check and maintainer objections
<!-- AC:END -->
