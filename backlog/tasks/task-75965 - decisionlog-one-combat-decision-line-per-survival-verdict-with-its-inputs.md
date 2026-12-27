---
id: TASK-75965
title: 'decisionlog: one combat decision line per survival verdict with its inputs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T14:49:00Z'
updated_date: '2026-12-27T14:50:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69438000
card: "decisionlog"
no_milestone: "lab trust support, log only"
branch: agent/decisionlog
lane: next
ship: on
result: "merged-ready, not verified live: one combat decision log line per acting survival verdict (action, rule, life/mana pct, belt counts, crowd, guard state), rate limited per action; quiet looks write none; no verdict changes; two-build test Paladin and Sorceress"
evidence: "log line: msg=\"combat decision\" action= rule= in a fight with a survival verdict"
verified: U
owns:
  - "internal/combat/decisionlog.go"
  - "internal/combat/decisionlog_test.go"
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator GO 2026-12-27 (lab trust): attribute retreat/drink/portal causes in the lab. Log only, no hash move. Done when the line is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an acting survival verdict writes one 'combat decision' line (action, rule, life/mana percent, belt counts, crowd, guard state), rate limited per action, quiet looks write none
- [x] #2 two-build test passes (Paladin, Sorceress), no verdict changes
<!-- AC:END -->
