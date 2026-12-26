---
id: TASK-75260
title: >-
  darkrows: close the dark rows of respec.planSwitch and loot.rulesEngineLate
  (owner 2026-12-20: retire the row, keep what ships)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T03:43:00Z'
updated_date: '2026-12-21T06:48:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: high
ordinal: 69147000
card: "darkrows"
no_milestone: "dark-launch review dates 12-23 and 12-25"
branch: agent/darkrows
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/env ./internal/loot ./internal/effcfg ./tools/knobdump ok; python3 -I tools/darklaunch/check.py ok; go run ./cmd/effcfg --app hash unchanged e328955b7c52; verified offline 2026-12-25 (verifysprint): go test -p 1 ./internal/env ./internal/loot ./internal/effcfg ./tools/knobdump ok; python3 -I tools/darklaunch/check.py ok; merge 4212f9a630"
result: "merged, not verified live (offline row retirement; no play behaviour change). Both dark rows are retired with a note; the planSwitch description loses its dark marker (knob and app-preset 1 unchanged), the rulesEngineLate knob max is now 1 (sell value 2 clamps to tidy, default 1 unchanged) and EngineStage clamps the late value."
verified: offline
owns:
  - "data/darklaunch/respec.planSwitch.json"
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "internal/env/tuning_loot.go"
  - "internal/env/tuning_respec.go"
  - "internal/loot/rulesengine.go"
  - "internal/loot/rulesengine_test.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-20: retire the dark ROW only; no shipped behaviour changes. review_by 2026-12-23 (planSwitch fails hygiene from 12-24) and 2026-12-25. Lever freeze: no new knob; a knob may be removed. Done when: both rows closed and the checks green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 respec.planSwitch: dark row closed as enabled in the app preset (free Akara respec only); knob and shipped feature unchanged
- [x] #2 loot.rulesEngineLate: sell stage (value 2) dropped, tidy stays ON (code default 1), knob description and dark row updated or closed; tools/darklaunch/check.py ok
<!-- AC:END -->
