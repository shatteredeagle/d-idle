---
id: TASK-75545
title: 'bosskitbudget: cap Town Portal spending and keep a boss-kit gold reserve'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75434
priority: medium
ordinal: 69298000
card: "bosskitbudget"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon arm shows fewer economy-stall lines and TP spend below 20 percent of shop gold"
started: 2026-12-23
owns:
  - "internal/bot/bosskit.go"
  - "internal/bot/bosskit_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 3 (150,717 gold in shops, 38 percent on TP scrolls, stash 52k to 0). The board door reads gold and scroll count as well as potions (see TASK-75434 bossgold for the purse floor after a retreat; do not duplicate, extend or merge with it) and the boss-kit withdrawal keeps a reserve. Any goal.go wiring is a patch in the report (hot file).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TP restock capped per run or per gold share; boss-kit reserve; tests on two builds
- [ ] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon arm shows fewer economy-stall lines and TP spend below 20 percent of shop gold (live check)
<!-- AC:END -->
