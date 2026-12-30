---
id: TASK-76196
title: 'bossportals2: boss runs hold two town portals at the door (escape + way home), gate and stage skip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T20:37:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69536000
card: "bossportals2"
serves: "player:boss runs never strand the hero without a way home"
branch: agent/bossportals2
lane: next
ship: on
evidence: log 'town portals N of 2' at a refused door; 'staging portal skipped' notes; go test ./internal/boss
verified: U
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encounter.go"
  - "internal/boss/stagecasts_test.go"
exclusive: []
contracts: []
result: "not started: card only (owner decision 2026-12-30, scoped by lane-bot). Depends on the hero card for the shop side; not verified live."
partial: true
partial_reason: "card only; code waits for the hero shop card (stage kit buys the scrolls first)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 every encounter row with portalBeforePull sets refusePull and pullMinTP 2 (data; owner decision 2026-12-30: one scroll for an emergency escape, one for the walk home); doorGate refuses with 'town portals N of 2' below it
- [ ] #2 stageUp skips the staging portal when it would leave fewer than the held minimum, tested with 0..4 casts for two builds (Sorceress and Paladin) in internal/boss/stagecasts_test.go
- [ ] #3 hero card (shop buys the stage kit scrolls to the same count before extra potions) merged first; go test -count=1 -short -p 1 ./internal/boss; tools/preflight-local.sh clean; result says merged, not verified live
<!-- AC:END -->
