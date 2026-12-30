---
id: TASK-76197
title: 'tpkit: stage kit buys town portal scrolls to the held target before extra potions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T20:45:00Z'
labels:
  - bot
  - bug
  - lane-hero
milestone: m-15
dependencies: []
priority: high
ordinal: 69536000
card: "tpkit"
serves: "bot-pilot"
branch: agent/tpkit
lane: next
verified: U
owns:
  - "internal/town/shop.go"
  - "internal/town/chores.go"
  - "internal/town/shop_test.go"
  - "internal/town/chores_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-30: boss runs need 2 town portal scrolls at the door (staging cast not counted). Must merge BEFORE lane-bot agent/bossportals2 (pullMinTP 2). Done when the stage kit holds the target on a poor hero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Stage kit buys TP scrolls up to TPScrollTarget (2 held at the door, 3 when staging) before potions beyond the first column, ignoring the poor-character cap and potionsFirst floor
- [ ] #2 Test passes for Sorceress and one other class; go vet and go test -p 1 ./internal/town clean
<!-- AC:END -->
