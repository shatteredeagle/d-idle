---
id: TASK-76196
title: 'bossportals2: boss runs hold two town portals at the door (escape + way home), gate and stage skip'
status: Verify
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
verified: U
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/encounter.go"
  - "internal/boss/stagecasts_test.go"
  - "internal/boss/andretreat_test.go"
  - "internal/bot/contracts.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/adapters.go"
exclusive: []
contracts: []
result: "merged, not verified live. All 9 portalBeforePull rows set refusePull and pullMinTP 2; stageUp skips the staging portal when it would leave fewer than the door minimum (note 'staging portal skipped (N casts left, the door needs M after it)'); the boss stage restock plan carries StageCasts 1 (bot.ChorePlan.StageCasts -> town.ChorePlan). Build-specific data: internal/boss/encounters.json. Tests run Sorceress and Paladin with 0..4 casts."
evidence: "go test -count=1 -short -p 1 ./internal/boss ./internal/bot ./cmd/d2bot; GOOS=windows go vet ./internal/boss"
updated_date: '2026-12-30 23:34'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every encounter row with portalBeforePull sets refusePull and pullMinTP 2 (data; owner decision 2026-12-30: one scroll for an emergency escape, one for the walk home); doorGate refuses with 'town portals N of 2' below it
- [x] #2 stageUp skips the staging portal when it would leave fewer than the held minimum, tested with 0..4 casts for two builds (Sorceress and Paladin) in internal/boss/stagecasts_test.go
- [x] #3 hero card (shop buys the stage kit scrolls to the same count before extra potions) merged first; go test -count=1 -short -p 1 ./internal/boss; tools/preflight-local.sh clean; result says merged, not verified live
<!-- AC:END -->
