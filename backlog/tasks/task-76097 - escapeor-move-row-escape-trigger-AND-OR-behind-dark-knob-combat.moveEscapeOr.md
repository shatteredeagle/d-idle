---
id: TASK-76097
title: 'escapeor: move-row escape trigger AND -> OR behind dark knob combat.moveEscapeOr'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T20:08:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69489000
card: "escapeor"
serves: "bot-pilot"
no_milestone: "dark knob, owner decision 2026-12-28"
branch: agent/escapeor
lane: next
ship: dark
verified: U
owns:
  - "internal/combat/move.go"
  - "internal/combat/move_test.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "data/darklaunch/combat.moveEscapeOr.json"
  - "release/gates.json"
exclusive: []
contracts: []
result: "merged, not verified live: combat.moveEscapeOr (default 0 = AND; 1 = OR, an arm at 0 or life pct 100 is disabled); graduates by paired earned arms (data/darklaunch/combat.moveEscapeOr.json flip_plan)"
evidence: "go test -p 1 ./internal/combat ./internal/env (TestEscapeTriggerOr, TestEscapeTriggeredDisabledArms); cfgpin ok fe2662d03e38; tools/preflight-local.sh"
knob:
  - "combat.moveEscapeOr"
updated_date: '2026-12-28 21:19'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-28 (r1128-03-5): escape on contact OR low life, behind dark knob. Done when preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.moveEscapeOr 0 keeps the AND trigger, 1 escapes on contact or on life, two builds tested
- [x] #2 dark row, knobs.md and config_hash pin updated
<!-- AC:END -->
