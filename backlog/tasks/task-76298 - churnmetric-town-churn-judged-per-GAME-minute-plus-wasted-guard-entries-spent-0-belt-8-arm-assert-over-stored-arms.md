---
id: TASK-76298
title: 'churnmetric: town churn judged per GAME minute plus wasted guard entries (spent 0, belt >= 8), arm-assert over stored arms'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T19:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69564000
card: "churnmetric"
serves: "evidence"
no_milestone: "follow-up of the att4 churn analysis"
branch: agent/churnmetric
lane: next
verify: live
verify_by:
  - "live-arm"
verified: U
result: "merged, not verified live: internal/churnmetric prints entries per game minute and wasted guard entries (two readings, A no shop line counts as 0, B needs a shop line) over stored arm dirs; test on Barbarian and Sorceress synthetic logs; docs/g1-churn-metric.md replaces the 3 per wall minute rule; no gate target set"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "arm-assert over the stored att4 arms prints the game-minute rate and the wasted-guard count; lab uses it in place of the 3/wall-min stop"
started: 2027-01-01
owns:
  - "internal/bot/townentry.go"
  - "docs/g1-churn-metric.md"
  - "internal/churnmetric/"
  - "tools/areas/areas.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator decision 2027-01-01 from the att4 churn analysis: per wall minute Sorceress and Paladin also run 4.1-5.7, so the 3/wall-min churn stop is mis-set. Barbarian per game min 0.21-0.47, Sorc 0.32-0.38, Pal 0.27-0.31. Find where the G1 watcher rule is documented and where stored-arm asserts live (owns may widen inside the bot lane, name the files). Hero lane fixes mercDownLeave separately.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 arm-assert over stored arm logs (fixture: ~/.cache/andyrecert/exp-g1-bar-att4-2027-01-01, Sorceress and Paladin arms as controls) reports town entries per GAME minute and the count of guard/town-portal entries that spent 0 gold with belt >= 8 potions; today 20-40 of 84 per 20-min Barbarian seed, target <= 5 after the hero fix
- [x] #2 the G1 watcher docs replace the 3 entries per wall minute rule with the game-minute rate and the wasted-guard count
- [ ] #3 Live check: arm-assert over the stored att4 arms prints the game-minute rate and the wasted-guard count; lab uses it in place of the 3/wall-min stop (live check)
<!-- AC:END -->
