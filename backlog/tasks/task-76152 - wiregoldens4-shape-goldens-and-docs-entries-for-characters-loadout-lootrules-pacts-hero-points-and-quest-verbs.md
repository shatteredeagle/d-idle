---
id: TASK-76152
title: 'wiregoldens4: shape goldens and docs entries for characters, loadout, lootrules, pacts, hero points and quest verbs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T16:22:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69512000
card: "wiregoldens4"
branch: "agent/wiregoldens4"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: fill golden gaps, batch 4"
lane: next
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens4_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
result: "11 new shape goldens for characters rules and POSTs, hero points POSTs, quest verbs (auto, handin, cancel), pacts POSTs and loot rules; merged, not verified live"
evidence: "go test -p 1 ./internal/watch; wirecheck 0 unpinned; leftovers listed in docs/watch-api.md batch 4"
updated_date: '2026-12-29 16:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shape goldens exist for the registered /api characters/*, loadout/*, lootrules/*, pacts, hero/points and quests verb routes that have none
- [x] #2 docs/watch-api.md names each new route
- [x] #3 Contract test, vet and preflight green
<!-- AC:END -->
