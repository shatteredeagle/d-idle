---
id: TASK-75717
title: 'd4gate4: state hashes and game-data tests for fid/timedstate-d4-r1 (base 4c5eb09ce vs tip f92130072)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-24T03:13:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69348000
card: "d4gate4"
no_milestone: "upstream PRs, decomp lane (gate 4 of the timedstate D4 pack)"
branch: agent/d4gate4
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the six exit-77 tests exit 0 on base and tip; d2ddet pair equal except the Taunt scenario curse field; result doc with writes after start 0"
started: 2026-12-23
controls: TODO
owns:
  - "docs/upstream/d4-gate4-result.md"
exclusive:
  - "d2d-lab-binary"
  - "fork-branch:fid/timedstate-d4-r1"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Full text: docs/upstream/d4-gate4-card-draft.md (read it first). Goal: close gate 4 (nothing else moved) of docs/contracts/upstream-pr.md for the one-line fix until = length == 0 ? ~0u : now + max(length,25)*40 in the curse do of components/game/fight/strike.cpp. Hours: per-package builds nice 19 any hour; d2ddet runs 23:00-07:00 window, hidden slot, max 3 runs. Out of scope: upstream posting, GitHub push, changing the fix, game.exe run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Part A: six exit-77 tests pass on tip and base
- [ ] #2 Part B: lab-patched base/tip d2ddet hashes equal except the Taunt scenario, result doc written
- [ ] #3 Live check: the six exit-77 tests exit 0 on base and tip; d2ddet pair equal except the Taunt scenario curse field; result doc with writes after start 0 (live check)
<!-- AC:END -->
