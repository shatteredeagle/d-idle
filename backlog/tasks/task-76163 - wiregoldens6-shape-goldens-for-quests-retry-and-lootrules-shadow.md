---
id: TASK-76163
title: 'wiregoldens6: shape goldens for quests retry and lootrules shadow'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T19:49:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69518000
card: "wiregoldens6"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: golden gaps, batch 6"
branch: agent/wiregoldens6
lane: next
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens6_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
result: "Shape goldens app-quests-retry (a real parked chunk via Exec.Report with CodeOwnExitBudget) and app-lootrules-shadow (real loot.Shadow report, idle: topRules null, not pinned); docs section batch 6. Merged, not verified live."
evidence: "go test -p 1 ./internal/watch; go test -race -count=3 on the new tests (worker host); tools/preflight-local.sh"
updated_date: '2026-12-29 20:02'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shape golden for POST /api/quests/<id>/retry (a minimal rig that parks a chunk) and GET /api/lootrules/shadow, or the card result says why not
- [x] #2 docs/watch-api.md names each
- [x] #3 Contract test, vet and preflight green
<!-- AC:END -->
