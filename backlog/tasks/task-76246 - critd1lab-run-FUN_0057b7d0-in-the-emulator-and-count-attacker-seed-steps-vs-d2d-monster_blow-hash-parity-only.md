---
id: TASK-76246
title: 'critd1lab: run FUN_0057b7d0 in the emulator and count attacker seed steps vs d2d monster_blow (hash parity only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T20:05:00Z'
labels:
  - d2d
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69551000
card: "critd1lab"
serves: "upstream"
no_milestone: "decomp critd1 TASK-76244 proposed lab card; value is state-hash parity only, low priority"
branch: agent/coord-1231c
lane: later
verified: U
result: "card only: not started; not verified live"
partial: true
partial_reason: "card filed from decomp critd1; work not started"
owns:
  - "backlog/tasks/"
  - "tools/emu/critd1_seedstep.py"
  - "docs/research/monster-record-seedstep-d1-trace.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: critd1 (TASK-76244) found d2d has no step matching game.exe's rand(1) at 0x57bc47 in FUN_0057b7d0; unproven, hash parity only, would move fork baselines. Plan and base (tools/emu/dc38_burn.py build) are in docs/research/monster-record-seedstep-d1-trace.md. Low priority: only worth doing if hash parity with game.exe matters. Done when: the step count k is read in the emulator and compared, or the owner drops it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 emulator run of FUN_0057b7d0 (type-1 attacker, zeroed stats, a few hundred seeds) reads seed pair +0x20/+0x24 and counts LCG steps k; d2d monster_blow step count compared on all-zero MonStats with sure set; verdict on the card
<!-- AC:END -->
