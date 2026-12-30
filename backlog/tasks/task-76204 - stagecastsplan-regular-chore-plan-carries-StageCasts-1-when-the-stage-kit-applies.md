---
id: TASK-76204
title: 'stagecastsplan: regular chore plan carries StageCasts 1 when the stage kit applies'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T23:27:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69538000
card: "stagecastsplan"
serves: "player:the boss stage keeps its staging portal and the two door scrolls"
branch: agent/stagecastsplan
lane: next
ship: on
result: "merged, not verified live. fullChores, withRouteKit and the task gate chores set StageCasts 1 when the plan buys antidotes; Antidotes 0 plans untouched. Tested Sorceress and Paladin."
evidence: "go test -count=1 -short -p 1 ./internal/bot (ok, 247s); go test -run StageCasts"
verified: U
owns:
  - "internal/bot/loop.go"
  - "internal/bot/task.go"
  - "internal/bot/stagecastsplan_test.go"
  - "backlog/tasks/task-76196 - bossportals2-boss-runs-hold-two-town-portals-at-the-door-escape-way-home-gate-and-stage-skip.md"
  - "cmd/d2bot/adapters.go"
  - "cmd/d2bot/bossstage.go"
  - "internal/boss/andretreat_test.go"
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/stagecasts_test.go"
  - "internal/bot/contracts.go"
exclusive: []
contracts: []
updated_date: '2026-12-30 23:52'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fullChores sets StageCasts 1 exactly when Antidotes > 0, tested for Sorceress and Paladin
- [x] #2 go test -count=1 -short -p 1 ./internal/bot; GOOS=windows vet unchanged; preflight clean; result merged, not verified live
<!-- AC:END -->
