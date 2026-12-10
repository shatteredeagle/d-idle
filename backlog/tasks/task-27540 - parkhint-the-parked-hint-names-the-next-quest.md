---
id: TASK-27540
title: 'parkhint: the Parked hint names the next quest from the quest board'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: low
ordinal: 26604000
card: "parkhint"
no_milestone: "housekeeping"
branch: agent/parkhint
lane: next
verified: offline
result: "The parked-by-cap row now reads 'Next: <quest>. <blurb> Tap Start on it, or give any order, to send the hero on.' from the board's first startable offer, 'Next: <nearest locked quest> ... Give any order' when nothing is offered, and the old generic text without a board. Cap logic and ADR 0036 untouched. Offline (Sorceress and Paladin desk tests)."
evidence: "go test ./internal/questboard -run ParkHint; go test ./cmd/d2bot -run PlayCap"
controls: "free: display text only"
owns:
  - "internal/questboard/parkhint.go"
  - "internal/questboard/parkhint_test.go"
  - "cmd/d2bot/playcapwire.go"
  - "cmd/d2bot/playcapwire_test.go"
  - "backlog/tasks/task-27540*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-10: keep the 60-minute cap, name the specific next quest in the Parked hint.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hint built from the board's next offer, next unlock, or the generic fallback; tested with two classes
<!-- AC:END -->
