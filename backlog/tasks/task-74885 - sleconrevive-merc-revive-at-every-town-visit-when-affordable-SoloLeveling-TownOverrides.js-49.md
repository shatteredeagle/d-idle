---
id: TASK-74885
title: 'sleconrevive: merc revive at every town visit when affordable (SoloLeveling TownOverrides.js:49)'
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
ordinal: 68964000
card: "sleconrevive"
no_milestone: "owner priority 1 SL economy"
branch: agent/slecrevivecode
lane: now
epic: epic-slecon
verified: U
partial: true
partial_reason: "card-only branch: the work is not started, this branch only files the card (owner priority 1, 2026-12-17)"
owns:
  - "internal/survival/revive.go"
  - "internal/survival/sleconrevive_test.go"
  - "internal/env/tuning_merc.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 8; ours internal/survival/revive.go:43-78 (value model and caps). merc_left_dead was 83 to 126 lines per run.

owns widened, approved by the coordinator 2026-12-17.

Finding: the production revive policy is internal/merc/policy.go ShouldRevive (not owned); survival/revive.go is a shadow value model (log only). The rule is carried by knob defaults in internal/env/tuning_merc.go: merc.reviveMaxPerHour 12 (was 2), merc.stopDeathsPerHour 12 (was 3), merc.stopGoldMult 1 (was 5). Blocked: four tests in internal/merc (farm_test.go, logs_test.go, policy_test.go) assert the old defaults and are outside owns.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 revive happens every visit when gold covers it, before the potion kit; two-build test
<!-- AC:END -->
