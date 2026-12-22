---
id: TASK-1181
title: 'arbitergrad: graduate bot.arbiterShadow (shadow always on, knob deleted)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:15:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 559000
card: "arbitergrad"
lane: now
ship: on
evidence: "docs/probes/ledger-proof-review-2026-11-28.md and docs/probes/userlook-sweep-2026-11-28.md: shadow is log-only and never acts; arbiterControl and arbiterFamilies need it and are enabled"
owns:
  - "internal/bot/shadow.go"
  - "internal/bot/arbiter_control.go"
  - "internal/bot/runner.go"
  - "internal/bot/shadow_test.go"
  - "internal/bot/ticklog_test.go"
  - "internal/bot/upkeepwire_test.go"
  - "internal/bot/sweep2_test.go"
  - "internal/bot/arbloop_test.go"
  - "internal/bot/arbiter_control_test.go"
  - "internal/env/tuning.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.arbiterShadow.json"
  - "docs/knobs.md"
  - "docs/arbiter.md"
exclusive: []
result: "GRADUATED bot.arbiterShadow: shadow always on, knob and off branch deleted, key in env.RetiredKnobs, ledger default-on, docs/knobs.md regenerated. Offline only, not verified live."
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the shadow never acts, so a window and drill add nothing; control needs it on. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shadow always on, knob and off branch deleted, key in env.RetiredKnobs, test that a tuning.json naming it loads
- [x] #2 Ledger row default-on with note, docs/knobs.md and docs/arbiter.md updated
- [x] #3 arbiter-replay and touched package tests pass
<!-- AC:END -->
