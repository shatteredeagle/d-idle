---
id: TASK-76079
title: 'missiledodge-core: register retired key combat.missileDodge'
status: Proposed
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
evidence: go test ./internal/env; no combat.missileDodge key in tuning
verified: U
owns:
  - "internal/env/retired_combat_missileDodge.go"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Core slice of TASK-76076 (pattern a8ff35deeb). Ships first; harmless while the knob still exists. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 retired_combat_missileDodge.go registers combat.missileDodge via retire(); go test ./internal/env green
<!-- AC:END -->
