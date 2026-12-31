---
id: TASK-76150
title: 'wiregoldens3: shape goldens and docs entries for inventory, vault, quests and update POST routes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T15:46:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69511000
card: "wiregoldens3"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: fill golden gaps, batch 3"
lane: next
branch: agent/wiregoldens3
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens3_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
result: "merged, not verified live: 13 shape goldens (inventory POSTs and refusal, vault pin/discard, quests start/mode, update actions and refusal); GET /api/inventory not serveable from internal/watch (fake desk only)"
evidence: "go test -p 1 ./internal/watch; GOOS=windows go vet; wirecheck.py 0 unpinned; tools/preflight-local.sh"
updated_date: '2026-12-29 16:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shape goldens exist for GET /api/inventory (if testable from internal/watch) and the inventory, vault, quests and update POST routes left by batch 2
- [x] #2 docs/watch-api.md names each new route
- [x] #3 Contract test, vet and preflight green
<!-- AC:END -->
