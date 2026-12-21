---
id: TASK-75331
title: 'census2bh: graduate the switches that only a test turns off: hero (6)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T20:17:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69200000
card: "census2bh"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/board-1221j
lane: waiting-owner
lane_note: "QUESTION to the owner: A1 says never-varying knobs qualify; rewrite the off-branch tests to remove 18 more switches (6 hero here, 12 in the bot card): OK?"
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change in town or combat counts"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Census pass 2b, hero half. TASK-75271 result lists these six as not graduated because tests pin the off value; no preset, arm or row sets them off, so only a test does. Graduating means deleting the switch, the off branch and the off-branch-only tests; the on path is unchanged. Metric: knob count down by 6 (hero), config hash changes. Review at 14 days. Owns widen to the readers found in internal/combat and internal/town; confirm with lane-of. QUESTION to the owner: A1 says never-varying knobs qualify; rewrite the off-branch tests to remove 18 more switches: OK?
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Remove the switch and its off branch for combat.castPerSkill, town.tomeFirst, combat.kiteEnabled, town.sellJunk, town.idScrollNeed, town.bankFirst; rewrite the tests that exercised only the off branch
- [ ] #2 Proof: pair.sh --compare identical before/after; release/gates.json config_hash recomputed (knob list is part of the hash)
- [ ] #3 Live check: the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change in town or combat counts (live check)
<!-- AC:END -->
