---
id: TASK-76199
title: 'tpstage: ChorePlan.StageCasts, stage kit holds TPScrollTarget plus the staging casts'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T21:45:00Z'
labels:
  - bot
  - bug
  - lane-hero
milestone: m-15
dependencies:
  - TASK-76197
priority: high
ordinal: 69537000
card: "tpstage"
serves: "bot-pilot"
branch: agent/tpstage
lane: next
verified: U
owns:
  - "internal/town/town.go"
  - "internal/town/shop.go"
  - "internal/town/chores.go"
  - "internal/town/stagescroll_test.go"
  - "internal/town/chores_test.go"
exclusive: []
contracts: []
result: "ChorePlan.StageCasts (default 0) added; stage kit target is TPScrollTarget+StageCasts, global target unchanged; merged, not verified live; the bot lane sets StageCasts=1 in a wiring card after this lands"
evidence: "D2_MPQ_DIR=$HOME/d2d-lab/data go test -p 1 ./internal/town ok incl. TestStageCastsRaiseStageKitScrollTarget (Sorceress+Paladin, casts 0 and 1); go vet ./internal/town ./internal/bot ./cmd/d2bot clean"
updated_date: '2026-12-30 21:59'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-30: 3 scrolls at the staging door (2 held at the door plus the staging cast). Lane-bot sets StageCasts=1 in the boss stage plan after this merges (wiring is a bot card). Depends on tpkit (#4705).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ChorePlan.StageCasts (default 0) raises the stage kit scroll target to TPScrollTarget+StageCasts; global TPScrollTarget unchanged
- [x] #2 Two-build test with tables (Sorceress+Paladin); stagescroll_test updated; go vet and go test ./internal/town clean
<!-- AC:END -->
