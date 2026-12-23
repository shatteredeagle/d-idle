---
id: TASK-75468
title: 'bossready-api: boss readiness floor and gap on /api/quests rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T23:25:00Z'
updated_date: '2026-12-23T02:52:00Z'
labels:
  - bot
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 69251000
card: "bossready-api"
branch: agent/bossready-api
result: 'merged, not verified live: QuestRow.bossReady (level, recommended, floor, merc variants, gaps) served from plandata.BossLevels; the handler is internal/watch plus questboard, not internal/api, so owns was widened'
lane: next
verified: U
evidence: "go test -p 1 ./internal/questboard ./internal/watch; goldens quests/next-* and contract app-quests-* regenerated, additions only"
owns:
  - "internal/api/"
  - "internal/questboard/bossready.go"
  - "internal/questboard/bossready_test.go"
  - "internal/questboard/desk.go"
  - "internal/watch/testdata/"
  - "docs/contracts/backend-contract.md"
exclusive: []
contracts:
  - backend-contract
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Live screen cannot show how far the hero is from the act boss (ux-review-2026-12-03 D2; /api/quests Andariel row says only 'too hard for now'). Additive field only: per boss row a recommended level or resist floor plus the hero's gap; values come from the ADR 0011 floors and the boss table (read them there, invent none). Freeze note 2026-12-16 allows additive wire changes. Done when: field served, documented, tested, nothing existing changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A new additive field on /api/quests boss rows serves the recommended level or resist floor (from the ADR 0011 floors and the boss table) and the hero's gap, and is documented in docs/contracts/backend-contract.md
- [x] #2 A Go test covers the field for the default Sorceress and one other class or build, and a boss with no floor returns the field absent or empty, not a guess
- [x] #3 No existing /api/quests field changes name, type or meaning (golden or contract check unchanged)
<!-- AC:END -->
