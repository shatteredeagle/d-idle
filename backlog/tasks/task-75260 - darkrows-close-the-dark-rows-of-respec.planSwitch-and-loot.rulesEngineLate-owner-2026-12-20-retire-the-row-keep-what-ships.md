---
id: TASK-75260
title: 'darkrows: close the dark rows of respec.planSwitch and loot.rulesEngineLate (owner 2026-12-20: retire the row, keep what ships)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T03:43:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: high
ordinal: 69147000
card: "darkrows"
no_milestone: "dark-launch review dates 12-23 and 12-25"
branch: agent/board-1220p
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/loot ./internal/env; tools/darklaunch/check.py ok
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
verified: U
owns:
  - "data/darklaunch/respec.planSwitch.json"
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "internal/env/tuning_loot.go"
  - "internal/env/tuning_respec.go"
  - "internal/loot/rulesengine.go"
  - "internal/loot/rulesengine_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-20: retire the dark ROW only; no shipped behaviour changes. review_by 2026-12-23 (planSwitch fails hygiene from 12-24) and 2026-12-25. Lever freeze: no new knob; a knob may be removed. Done when: both rows closed and the checks green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 respec.planSwitch: dark row closed as enabled in the app preset (free Akara respec only); knob and shipped feature unchanged
- [ ] #2 loot.rulesEngineLate: sell stage (value 2) dropped, tidy stays ON (code default 1), knob description and dark row updated or closed; tools/darklaunch/check.py ok
<!-- AC:END -->
