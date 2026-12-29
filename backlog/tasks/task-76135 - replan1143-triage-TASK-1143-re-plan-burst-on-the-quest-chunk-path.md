---
id: TASK-76135
title: 'replan1143: triage TASK-1143 re-plan burst on the quest-chunk path'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T05:21:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69507000
card: "replan1143"
serves: "bot-pilot"
no_milestone: "owner decisions 2026-12-28"
branch: agent/replan1143
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "count 'action cancelled: re-plan' per level-up on a quest chunk run"
started: 2026-12-29
owns:
  - "docs/probes/replan-1143-triage-2026-12-29.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 triage doc names the cause of the 1069 and 142/124 line counts with log evidence
- [ ] #2 regression guard decision recorded (fix or false alarm)
- [ ] #3 Live check: count 'action cancelled: re-plan' per level-up on a quest chunk run (live check)
<!-- AC:END -->
