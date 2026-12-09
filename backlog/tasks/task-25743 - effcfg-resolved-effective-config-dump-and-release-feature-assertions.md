---
id: TASK-25743
title: 'effcfg: resolved effective config dump and release feature assertions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T17:12:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 25619000
card: "effcfg"
no_milestone: "process tooling from the setup-failures review"
branch: agent/effcfg
lane: next
verified: U
owns:
  - "cmd/effcfg/"
  - "internal/effcfg/"
  - "internal/apppreset/"
  - "release/features.json"
  - "docs/process/effective-config.md"
  - "internal/scenario/d2dargs.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/gearpolicy.go"
  - "cmd/d2bot/effcfg_test.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/effcfg_test.go"
  - "tools/preflight-local.sh"
  - "tools/ci/"
  - "internal/scenario/result.go"
  - "tools/provingground/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Recommendation 1 of docs/research/setup-failures-fable-review-2026-12-09.md. Done when the five criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2bot-less tool cmd/effcfg prints the resolved config (app, lab, scenario row) as one JSON with a hash
- [ ] #2 release/features.json plus a default go test that asserts every feature against the app config and names the missing knob or flag
- [ ] #3 lab default golden test; preflight and ci hygiene run the assertion and the release dry run on release paths
- [ ] #4 config_hash and dump path in the d2scenario run result
- [ ] #5 docs/process/effective-config.md
<!-- AC:END -->
