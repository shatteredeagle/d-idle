---
id: TASK-1205
title: 'tabplace: pure vault tab placer and data/vault/tabs.json'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 568000
card: "tabplace"
lane: next
ship: on
evidence: go test ./internal/vaultplace (table cases of design 5.3 plus property test); unused at runtime until card tabwire wires it, so no canary log line yet
owns:
  - "internal/vaultplace"
  - "data/vault/tabs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 2 of docs/design/vault-tabs-2026-11-28.md section 14. Done when the pure placer and its data file are in with tests.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Placer Plan/PlanPlayer with both chains, affinity tiers, currency caps, stacks of 5, dry run
- [ ] #2 data/vault/tabs.json with loader and validation, all numbers tagged U
- [ ] #3 Table tests of the design's worked examples and a property test, weapon and gem item classes
<!-- AC:END -->
