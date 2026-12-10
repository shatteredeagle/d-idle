---
id: TASK-32633
title: 'cfgorder: one knob precedence table, tested across all layers (0.1.8)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-10T17:26:00Z'
labels:
  - bot
  - chore
milestone: m-21
dependencies:
  - TASK-32632
priority: medium
ordinal: 31013000
card: "cfgorder"
branch: agent/cfgorder
lane: next
ship: on
evidence: go test ./internal/bot -run TunerOrder passes; effcfg hash of --app, --lab and every scenario row equal before and after
verified: U
owns:
  - "internal/bot/tuner_order_test.go"
  - "internal/effcfg/"
  - "docs/knobs.md"
  - "docs/process/effective-config.md"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/effcfg_bind_test.go"
  - "cmd/d2bot/automation.go"
  - "cmd/d2bot/automation_test.go"
  - "cmd/d2bot/automation_dash_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/bot/tuner.go"
  - "internal/automation/order_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-10 18:31'
partial: true
partial_reason: "AC2 (effcfg table vs bot for lab and scenario rows) not done; AC5 superseded by the owner decision of 2026-12-10 (dashboard beats automation is a deliberate behaviour change, app hash unchanged)"
result: "Partial and scope-changed by the owner decision 2026-12-10. Done: tested order (internal/bot/tuner_order_test.go: matrix over two classes and two heroes, adjacent pairs, doc marker check), docs/knobs.md section 1, effective-config Limits and the ladder.go comment state it; dashboard edit now beats an earned automation (bot.NewTunerAuto, cmd/d2bot automationPost; tests in internal/bot, internal/automation, cmd/d2bot). Not done: AC2 (effcfg table vs bot for lab and scenario rows) and the merge of the three sites (the table test shows no disagreement). Behaviour change is intended (AC4/AC5 superseded by the owner line); effcfg hash bfaf8094fdc6 for --app unchanged (go run ./cmd/effcfg --app --check). Env-dependent hash fix is agent/shipdigest. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the tuner replaced the app preset twice; tunefix fixed and tested that, but the order is still written wrong in three places and implemented in three (withPlayerTuning, Tuner.build, effcfg applyLayers). Scope: docs/research/config-scope-2026-12-10.md section 2 item 3. Tests and text first; merge the three sites into one only if the table test shows they disagree. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one table test builds a tuning through the real NewTuner path for every adjacent pair of the layers (code default, handicap profile, mode overlay, player preset, d.idle preset, config file, saved tuning.json per instance and per character, post hooks: ladder flag and earned automations) and asserts the later layer wins and Value names the source
- [ ] #2 for --app, --lab and every scenario row the knob table effcfg prints equals the tuning the bot builds; profile and mode overlay are modelled or reported as a warning the test asserts
- [x] #3 docs/knobs.md section 1, docs/process/effective-config.md Limits and the comment at cmd/d2bot/ladder.go:646 state the tested order; a marker block makes the test fail when doc and table drift
- [x] #4 the automation-versus-dashboard order (an earned automation's knob overwrites a saved dashboard edit, a config-file key beats it) is tested as it is today and the owner question is in the result; no order changes without the owner's line
- [ ] #5 zero behaviour change: no non-test Go statement changes (comment only in ladder.go); the config hash of --app, --lab and all scenario rows is equal before and after (list in the result)
<!-- AC:END -->
