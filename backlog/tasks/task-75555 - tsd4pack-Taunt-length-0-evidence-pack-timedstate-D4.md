---
id: TASK-75555
title: 'tsd4pack: Taunt length-0 evidence pack (timedstate D4)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T14:26:00Z'
updated_date: '2026-12-23T15:50:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
dependencies: []
priority: medium
ordinal: 69304000
card: "tsd4pack"
no_milestone: "decomp lane, outside the milestones"
branch: agent/tsd4pack
lane: next
verified: U
owns:
  - "docs/research/pr-timedstate-d4-evidence-pack.md"
  - "tools/emu/tsd4_fight.py"
  - "tools/emu/tsd4_lentab.py"
exclusive: []
contracts: []
result: 'd2d-real before/after measured: mix 16,950 of 100,000, Taunt focus 81,379 of 100,000, exhaustive pairs 18,930 of 109,230 differ before, 0 after; mutants M2 M5 M9 killed (M11 M12 equivalent); fork branch fid/timedstate-d4-r1 tip f92130072 (private remote only). PROOF: incomplete (R4 live drill for the end-by-another-path link, no verifier report). Offline, not verified live.'
evidence: 'tools/emu/run-py.sh tsd4_fight.py gen|focus|pairs/game/cmp against test_state_length --state-length of the fork branch; pr_guard 0 FAIL 0 WARN'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Move timedstate D4 toward a contract-passing pack; offline, no game.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2d-real harness: before count measured on the fork's own code
- [x] #2 fix on private fork branch fid/timedstate-d4-r1: after 0, mutants killed
- [x] #3 pack with PROOF status and lab card draft
<!-- AC:END -->
