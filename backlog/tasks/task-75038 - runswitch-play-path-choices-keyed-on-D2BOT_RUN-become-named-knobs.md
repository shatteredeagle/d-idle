---
id: TASK-75038
title: 'runswitch: play-path choices keyed on D2BOT_RUN become named knobs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T09:04:00Z'
updated_date: '2026-12-18T09:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69008000
card: "runswitch"
branch: agent/runswitch
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): four preset knobs (bot.presetGear, presetRepair, presetGivers, presetFarmReset) with defaults that reproduce today; unit tests per preset (TestRunPreset*) are the proof; no play change at default. Original result: merged, not verified live. Four knobs bot.presetGear, bot.presetRepair, bot.presetGivers, bot.presetFarmReset (0 follows D2BOT_RUN = today, 1 app path, 2 measured path); defaults reproduce today in both measured and app, so measured-run behaviour and pins are unchanged, but the effcfg config hash (NIGHT_CFG 97739ada4ec3) changes because four new knobs exist. Gear and repair presets are read at wiring time: config knobs always, the final tuning only after applyRunPresets is called (two lines in d2dbackend.go and live.go, outside owns). effcfg.go:191 still shows the measured layer for gear."
evidence: "go test -p 1 ./cmd/d2bot ./internal/bot ./internal/env on the worker host; TestRunPresetGear, TestRunPresetGearFinalTuning, TestRunPresetRepairGate, TestRunPresetQuestGivers, TestRunPresetFarmReset (Sorceress and Paladin), TestPresetApp; cleanup 2026-12-20: internal/env/tuning_bot.go tests on origin/main; merge 46c35e54b6 (agent/runswitch)"
owns:
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "cmd/d2bot/gearpolicy.go"
  - "cmd/d2bot/repairwire.go"
  - "internal/bot/givers.go"
  - "internal/bot/farmreset.go"
  - "internal/bot/farmreset_test.go"
  - "internal/bot/givers_test.go"
  - "internal/env/tuning_bot_hourfix_test.go"
  - "cmd/d2bot/runpreset_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/project-review-2026-12-18.md Q2-1 (VERIFIED): a measured run (D2BOT_RUN set) takes other code paths than the packaged app: cmd/d2bot/gearpolicy.go:19-24 (gear and points decisions: measured runs keep the old equip/swap/buy/spend paths), cmd/d2bot/repairwire.go:130 (repair controller bound only when D2BOT_RUN is empty), internal/bot/givers.go:12 (quest-giver visits off in a named run), internal/bot/farmreset.go:123 (no farm reset); plus not wired in a run: playcapwire.go:24, pausewire.go:17, recallwire.go:13, vaultkeep.go:39, automation.go:21 (outside this card's owns: list them in the report, one card each later). 32 non-test reads in 24 files. So no gate or soak exercised the product's repair, giver, vault-keep or unlock paths. Fix: split the variable: refusals of player orders and writes stay keyed on the run marker; the four play-path choices above move to named knobs visible in effcfg that a scenario row sets, default = the product value; a row can then run the app preset. Changing a default changes pins (NIGHT_CFG hash 97739ada4ec3): say so in the result and keep the measured-run defaults equal to today's so existing runs stay comparable. Two-build test per AGENTS.md. Hot file internal/bot/goal.go not touched.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 four play paths are named knobs in effcfg, measured-run default unchanged
- [x] #2 two-build test; other D2BOT_RUN reads listed in the report
<!-- AC:END -->
