---
id: TASK-4910
title: 'parkletgo: the quest board releases a parked chunk after a short wait and moves on'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-06T23:30:00Z'
updated_date: '2026-12-06T23:30:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 734000
card: "parkletgo"
no_milestone: "owner decision 2026-12-06 (popup): a parked chunk must not hold the board"
branch: agent/parkletgo
lane: next
verified: U
ship: on
owns:
  - "internal/questboard/release.go"
  - "internal/questboard/release_test.go"
  - "internal/questboard/desk_release.go"
  - "internal/questboard/plan.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/desk.go"
  - "internal/scenario/taps.go"
  - "internal/env/tuning_quests.go"
  - "internal/bot/questauto.go"
  - "internal/bot/actgate.go"
  - "internal/bot/questrelease.go"
  - "internal/bot/questboard.go"
  - "docs/questboard.md"
evidence: "job 20261206-200220-173a4b-f1fcec: tools_of_the_trade/malus parked (gave_up, route guard life 180, had 165) and held Andariel, the Cain scroll and the Countess for about 1.7 h"
result: "TODO"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a parked chunk is a live run and, with one quest live at a time, held the whole board (1.7 h in a fresh earned Paladin run). Done when: after quests.parkReleaseMin the board lets go of a park, other ready quests start under their unchanged gates, the released chunk is retried with a bounded back-off, and the player's Pause and Stop stay in charge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A parked head is released after quests.parkReleaseMin (default 10, ships on); the offer says when; Andariel starts when its gate is met
- [ ] #2 Retry back-off (doubling wait, quests.parkReleaseRetries, then a level/gear/gold change); no starvation of other quests
- [ ] #3 Player Pause releases and starts nothing; a player Stop is never retried by the board; the player's Start clears the record
- [ ] #4 Away card line "Parked X (why). Moved on to Y."; tests on Paladin and Sorceress
<!-- AC:END -->
