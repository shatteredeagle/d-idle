---
id: TASK-76079
title: 'missiledodge-core: register retired key combat.missileDodge'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T17:56:00Z'
labels:
  - bot
  - chore
  - lane-core
dependencies: []
priority: low
ordinal: 69481000
card: "missiledodgecore"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/missiledodge-core
lane: next
ship: on
evidence: go vet ./internal/env && go test -p 1 ./internal/env (ok); file is one line identical in form to retired_combat_threatDodge.go
verified: U
result: merged, not verified live (card ships first; key still live, retire() only registers it)
owns:
  - "internal/env/retired_combat_missileDodge.go"
  - "backlog/tasks/task-76080 - missiledodge-hero-delete-combat.missileDodge-knob-and-sidestep-code.md"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
updated_date: '2026-12-28 18:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Core slice of TASK-76076 (pattern a8ff35deeb). Ships first; harmless while the knob still exists. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 retired_combat_missileDodge.go registers combat.missileDodge via retire(); go test ./internal/env green
<!-- AC:END -->
