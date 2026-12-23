---
id: TASK-75468
title: 'bossready-api: boss readiness floor and gap on /api/quests rows'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T23:25:00Z'
labels:
  - bot
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 69251000
card: "bossready-api"
branch: agent/board-1222b
result: 'not started: card only'
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
lane: next
verified: U
owns:
  - "internal/api/"
  - "docs/contracts/backend-contract.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Live screen cannot show how far the hero is from the act boss (ux-review-2026-12-03 D2; /api/quests Andariel row says only 'too hard for now'). Additive field only: per boss row a recommended level or resist floor plus the hero's gap; values come from the ADR 0011 floors and the boss table (read them there, invent none). Freeze note 2026-12-16 allows additive wire changes. Done when: field served, documented, tested, nothing existing changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A new additive field on /api/quests boss rows serves the recommended level or resist floor (from the ADR 0011 floors and the boss table) and the hero's gap, and is documented in docs/contracts/backend-contract.md
- [ ] #2 A Go test covers the field for the default Sorceress and one other class or build, and a boss with no floor returns the field absent or empty, not a guess
- [ ] #3 No existing /api/quests field changes name, type or meaning (golden or contract check unchanged)
<!-- AC:END -->
