---
id: TASK-1188
title: 'mgmtgrad: graduate ui.managementFast (default-on, knob deleted)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:24:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 564000
card: "mgmtgrad"
lane: next
ship: on
evidence: docs/probes/managementfast-synthetic-2026-11-28.md
result: "knob ui.managementFast deleted (retired key); fast lane on by default except named runs, fallbacks to the queue kept with reasons; synthetic proof only (ADR 0031), not verified live; build-specific: none (Sorceress and Paladin tests)"
owns:
  - "internal/env/"
  - "internal/bot/recall.go"
  - "internal/bot/recall_test.go"
  - "internal/invdesk/"
  - "internal/watch/recallapi_test.go"
  - "cmd/d2bot/invverbs.go"
  - "data/darklaunch/ui.managementFast.json"
  - "docs/knobs.md"
  - "docs/process/management-fast-path.md"
  - "tools/provingground/scenarios/"
  - "tools/itemverbs/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob ui.managementFast deleted and listed in RetiredKnobs; fast lane, item verbs and Recall now on by default except in a named run
- [x] #2 Fallbacks to the queue kept with the reason named
- [x] #3 Ledger row default-on, knobs.md regenerated, scenarios and docs fixed
<!-- AC:END -->
