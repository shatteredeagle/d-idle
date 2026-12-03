---
id: TASK-1205
title: 'tabplace: pure vault tab placer and data/vault/tabs.json'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
updated_date: '2026-11-29T05:44:00Z'
labels:
  - bot
  - feature
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 568000
card: "tabplace"
lane: next
ship: on
evidence: go test ./internal/vaultplace (table cases of design 5.3 plus property test); unused at runtime until card tabwire wires it, so no canary log line yet
owns:
  - "internal/vaultplace/"
  - "data/vault/tabs.json"
exclusive: []
contracts: []
result: "Pure vault tab placer internal/vaultplace (drop chain: affinity and currency claimers in tab order, main-tab filter door, main, plain overflow, nowhere; player chain ends on the shelf; affinity tiers, per-type currency caps, gem and rune stacks of 5 in grid tabs, dry run) and data/vault/tabs.json with its loader; all numbers placeholders (U). Not wired yet (card tabwire). Not verified live: unit and property tests only. Build-specific: nothing; item types come from the caller."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 2 of docs/design/vault-tabs-2026-11-28.md section 14. Done when the pure placer and its data file are in with tests.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Placer Plan/PlanPlayer with both chains, affinity tiers, currency caps, stacks of 5, dry run
- [x] #2 data/vault/tabs.json with loader and validation, all numbers tagged U
- [x] #3 Table tests of the design's worked examples and a property test, weapon and gem item classes
<!-- AC:END -->
