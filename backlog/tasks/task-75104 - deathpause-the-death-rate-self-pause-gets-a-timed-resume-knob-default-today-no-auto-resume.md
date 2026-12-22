---
id: TASK-75104
title: >-
  deathpause: the death-rate self-pause gets a timed resume (knob, default today
  = no auto-resume)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T02:41:00Z'
updated_date: '2026-12-19T03:25:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69033000
card: "deathpause"
branch: agent/board-1220n
lane: next
verified: U
result: "merged, default unchanged (bot.deathPauseResumeMin 0 = no auto-resume), NOT promoted (arm-baseline knob drop approved by the owner 2026-12-20); the live log-line check is dropped. Not verified live."
evidence: "go test -p 1 -run TestDeathPauseResumeKnob ./internal/bot; ./internal/env ./tools/knobdump ./internal/effcfg ./cmd/d2bot green"
owns:
  - "internal/bot/death.go"
  - "internal/bot/deathpause_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "data/darklaunch/bot.deathPauseResumeMin.json"
exclusive: []
contracts: []
partial: true
partial_reason: "closed or moved by the coordinator on the owner answers of 2026-12-20 (Verify walk-through); the unticked live boxes were not run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of GB6190 (frozen at 21:05:40, 2026-12-18; log in the lab run dir GB6190/frozen-GB6190.log; not verified live): a REAL hang in the RUNNER's death-rate self-pause: internal/bot/death.go:190-199: when deaths in the last hour >= PauseDeathsPerHour (8, tuning_bot.go:217) it sets paused and selfStop and NEVER sets autoResumeAt; loop.go:946-949 autoResumed() stays false while autoResumeAt is zero; Resume() is only called by the goal manager's Start from ModePaused (manager.go:794) and operator/pact wiring (cmd/d2bot/pactwire.go:142); the failsafe ladder and stuck watchdog skip StatePaused (observe.go:432-436, stall.go:24-31); the ladder's own self-pause (loop.go:833) calls autoResumeIn, this one does not. Result: an unattended run freezes forever (stuckFor 115996 s in the log). Change: after setting selfStop at death.go:195-199 set r.autoResumeAt = Clock.Now() + a delay (reuse selfPause(msg), loop.go:887, or selfPauseDelay with 5-60 min backoff), log 'self pause ended by timeout'. OPEN owner question: 'Resume when you have looked at the death log' reads as attended-play behaviour; ADR 0034 says d.idle never waits. Ship as a KNOB bot.deathPauseResumeMin (default 0 = today, no auto-resume; lab/soak rows set it via D2SCEN_KNOBS), dark-launch row with enable criteria = an unattended arm that no longer freezes; the owner decides later whether the default changes. Tests: extend internal/bot/runner_test.go:462 (PauseDeathsPerHour=2): advance the fake clock past the delay, assert unpaused; default 0 unchanged; Sorceress and one other class table. Whole-package tests on the worker host between gate batches. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 timed resume behind a knob, default unchanged, fake-clock test, two builds
<!-- AC:END -->
