---
id: TASK-25743
title: 'effcfg: resolved effective config dump and release feature assertions'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T17:12:00Z'
updated_date: '2026-12-10T13:37:00Z'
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
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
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
result: "Offline only, not verified live. cmd/effcfg (--app, --lab, --scenario ROW, --check, --caps), internal/effcfg, shared data in internal/apppreset, release/features.json (11 features, 2 off items), default go tests plus d2bot and didlebundle binding tests, lab golden, hooks in check.sh and preflight-local.sh (release dry run on release paths), config_hash and config_dump in d2scenario results, docs/process/effective-config.md. No default changed."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Recommendation 1 of docs/research/setup-failures-fable-review-2026-12-09.md. Done when the five criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2bot-less tool cmd/effcfg prints the resolved config (app, lab, scenario row) as one JSON with a hash
- [x] #2 release/features.json plus a default go test that asserts every feature against the app config and names the missing knob or flag
- [x] #3 lab default golden test; preflight and ci hygiene run the assertion and the release dry run on release paths
- [x] #4 config_hash and dump path in the d2scenario run result
- [x] #5 docs/process/effective-config.md
<!-- AC:END -->
