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
result: "gate 4 PARTIAL: base vs tip hashes identical for the passive-zombie scenario, the no-cast Taunt control and a 10,594-command full-bot pair (seed 23); the Taunt scenario differs from frame 25 (199 of 201 samples), deterministic, explained by the cast; confinement to the curse field not shown (whole-state hash); test_sk_resist 48,028 cases identical; five of six exit-77 tests not reported. Not a full pass."
partial: true
partial_reason: "Part A: only test_sk_resist reported (five of six exit-77 tests not); Part B hashes done, confinement to the curse field not shown (whole-state hash); live check stays open"
live_check: "the six exit-77 tests exit 0 on base and tip; d2ddet pair equal except the Taunt scenario curse field; result doc with writes after start 0"
started: 2026-12-23
controls: TODO
evidence: "docs/upstream/d4-gate4-result.md; lab traces base/tip existing, taunt-ctl, taunt (cmp and sample diff re-read 2027-01-01); pair journals d4b-A vs d4t-B byte-identical; sk.base.data == sk.tip.data (48,028 cases); driver ops agent/d4gate4 d49bb6b64"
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
- [x] #2 Part B: lab-patched base/tip d2ddet hashes equal except the Taunt scenario, result doc written
- [ ] #3 Live check: the six exit-77 tests exit 0 on base and tip; d2ddet pair equal except the Taunt scenario curse field; result doc with writes after start 0 (live check)
<!-- AC:END -->
