---
id: TASK-23501
title: 'planrespecgo: player plan switch uses the free respec first, then gold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T20:20:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 18211000
card: "planrespecgo"
branch: agent/planrespecgo
lane: next
verified: U
owns:
  - "internal/points/switch.go"
  - "internal/watch/funwire.go"
  - "internal/points/desk.go"
  - "cmd/d2bot/switchwire.go"
  - "cmd/d2bot/switchwire_test.go"
  - "docs/knobs.md"
  - "backlog/tasks/task-23101 - planrespec-scope-the-Plan-page-change-plan-respec-not-built.md"
  - "docs/research/plan-page-respec-2026-12-08.md"
  - "internal/points/switch_test.go"
  - "internal/points/respecstate.go"
  - "internal/points/store.go"
  - "internal/points/autoalloc.go"
  - "internal/points/road.go"
  - "internal/bot/respec.go"
  - "internal/bot/respecswitch_test.go"
  - "internal/env/tuning_respec.go"
  - "data/darklaunch/respec.planSwitch.json"
  - "internal/watch/pointsapi.go"
  - "internal/watch/pointsswitch_test.go"
  - "internal/watch/web/points.js"
  - "internal/watch/web/buildcards.js"
  - "internal/watch/web/planband.js"
  - "internal/watch/web/points.css"
  - "cmd/d2bot/respecwire.go"
  - "cmd/d2bot/respecd2d.go"
  - "cmd/d2bot/pointswire.go"
  - "docs/respec-driver.md"
  - "tools/uishots/fixtures_builds.go"
  - "tools/uishots/plancheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 POST /api/hero/respec: free token first, else gold, clear refusals, dark knob respec.planSwitch
- [ ] #2 Plan page button and confirm sentence
- [ ] #3 Tests: two classes, free/gold/short/wrong place, plan-driven path unchanged
<!-- AC:END -->
