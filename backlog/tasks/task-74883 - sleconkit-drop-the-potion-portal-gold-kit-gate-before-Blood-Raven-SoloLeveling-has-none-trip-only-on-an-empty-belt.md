---
id: TASK-74883
title: 'sleconkit: drop the potion/portal/gold kit gate before Blood Raven (SoloLeveling has none; trip only on an empty belt)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68962000
card: "sleconkit"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleconkit
lane: now
epic: epic-slecon
verified: U
partial: true
partial_reason: "card-only branch: the work is not started, this branch only files the card (owner priority 1, 2026-12-17)"
owns:
  - "internal/task/gate.go"
  - "internal/task/route.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 2: ours internal/task/gate.go:30,50-62 and route.go:286; SL MiscOverrides.js:307-355. Keep the fight-or-flee survival rules; only the pre-gate on kit goes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Blood Raven gate no longer needs 4 healing, 4 mana, 2 portal charges and 250 gold; Sorceress reaches Blood Raven in the arm run; two-build test
<!-- AC:END -->
