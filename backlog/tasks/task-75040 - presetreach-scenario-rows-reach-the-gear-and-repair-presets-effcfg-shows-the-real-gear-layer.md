---
id: TASK-75040
title: 'presetreach: scenario rows reach the gear and repair presets, effcfg shows the real gear layer'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T09:28:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69009000
card: "presetreach"
branch: agent/presetreach
lane: next
verified: U
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "internal/effcfg/effcfg.go"
  - "internal/effcfg/effcfg_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of runswitch (TASK-75038; start after it has merged). Gear and repair are decided while the stack is wired, before a scenario row's tuning.json merges, so only config knobs reach bot.presetGear and bot.presetRepair. Add applyRunPresets(&tune) (written and tested in cmd/d2bot/gearpolicy.go) after the tuner is created at cmd/d2bot/d2dbackend.go:262 and cmd/d2bot/live.go:71. Also internal/effcfg/effcfg.go:191 shows the measured gear layer unconditionally, so effcfg misreports gear under presetGear=1: fix. Defaults unchanged (0 follows D2BOT_RUN). Two-build test. NIGHT_CFG hash may change again: say so in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rows reach presetGear and presetRepair, tested
- [ ] #2 effcfg reports the gear layer correctly under presetGear=1
<!-- AC:END -->
