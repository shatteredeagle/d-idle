---
id: TASK-75040
title: >-
  presetreach: scenario rows reach the gear and repair presets, effcfg shows the
  real gear layer
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T09:28:00Z'
updated_date: '2026-12-18T10:38:00Z'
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
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): effcfg shows the real gear layer for presetGear 0/1/2 and the presets reach the gear and repair wiring; TestGearLayerFollowsPreset (two classes) and the before/after JSON identity are the proof; tooling, no play change at default. Original result: merged, not verified live. applyRunPresets(&tune) is now called after tuner.SetMode in d2dbackend.go and live.go, so a row/tuning.json bot.presetGear and bot.presetRepair reach the gear and repair wiring. effcfg lays the measured gear layer only when the config-level preset says measured (0 with the marker, 2, or D2BOT_GEAR=bot) and takes it back for a final preset 1, so presetGear 0/1/2 shows the real gear layer. Defaults unchanged: effcfg JSON of app, lab and a scenario row is byte-identical to before (compared before/after), so the NIGHT_CFG hash does not change from this card. The wiring call itself has no new test (cmd/d2bot tests are outside owns); applyRunPresets and the repair gate are covered by cmd/d2bot/runpreset_test.go."
evidence: "go test ./internal/effcfg (TestGearLayerFollowsPreset, two classes, presetGear 0/1/2 with and without marker); before/after JSON identical for app, lab, scenario; go vet and the worker-host test run; cleanup 2026-12-20: internal/effcfg tests on origin/main; merge 53ec6afbd2 (agent/presetreach)"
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
- [x] #1 rows reach presetGear and presetRepair, tested
- [x] #2 effcfg reports the gear layer correctly under presetGear=1
<!-- AC:END -->
