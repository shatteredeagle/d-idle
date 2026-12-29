---
id: TASK-76149
title: 'wiregoldens2: shape goldens and docs entries for vault, inventory, quests, support and update routes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T15:04:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69510000
card: "wiregoldens2"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: fill golden gaps, batch 2"
lane: next
verified: U
branch: agent/wiregoldens2
result: "merged, not verified live: shape goldens app-vault-shop(-buy), app-vault-cube(-combine), app-vault-recipes, app-support(-bundle,-file,-send), app-update-check, app-update-setting. Skipped: GET /api/inventory (view built in cmd/d2bot, only a fake in watch tests); quests and update GETs already had goldens; remaining POSTs listed in docs/watch-api.md."
evidence: "go test -p 1 ./internal/watch; UPDATE_CONTRACT=1 for the new goldens only"
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens2_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
updated_date: '2026-12-29 15:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shape goldens exist for the registered /api vault, inventory, quests, support and update routes that have none
- [x] #2 docs/watch-api.md names each new route
- [x] #3 Contract test, vet and preflight green
<!-- AC:END -->
