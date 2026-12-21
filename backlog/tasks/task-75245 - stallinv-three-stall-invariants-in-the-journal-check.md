---
id: TASK-75245
title: 'stallinv: three stall invariants in the journal check'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69136000
card: "stallinv"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 4, model Sonnet, size S. No dependency. Owner approved the NOW set 2026-12-20. Freeze rule 1 applies: no new knob. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Three journal invariants: hero dead with no respawn action for 60 virtual s; one safety verdict repeated 3 times with no executed action; more than 30 virtual s in the field with no state read. Each writes 'stall' with the step name. No new knob (constants)
- [ ] #2 Fires on the recorded RN6181 window replayed through a rig; the count appears on the panel
<!-- AC:END -->
