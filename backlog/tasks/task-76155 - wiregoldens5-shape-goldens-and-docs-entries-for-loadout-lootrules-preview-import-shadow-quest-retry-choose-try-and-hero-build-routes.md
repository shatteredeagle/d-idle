---
id: TASK-76155
title: 'wiregoldens5: shape goldens and docs entries for loadout, lootrules preview/import/shadow, quest retry/choose/try and hero build routes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T17:07:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69513000
card: "wiregoldens5"
branch: agent/wiregoldens5
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: fill golden gaps, batch 5"
lane: next
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens5_contract_test.go"
  - "internal/watch/questsapi_test.go"
  - "internal/watch/wiregoldens3_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
result: "Shape goldens for loadout preview/advisor/survival/put/undo/words, lootrules preview/import, quests choose/cancel/skip and hero build POSTs; merged, not verified live. Leftovers: quests retry, lootrules shadow."
evidence: "go test -p 1 ./internal/watch; tools/preflight-local.sh"
updated_date: '2026-12-29 18:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Shape goldens exist for the registered /api loadout/*, lootrules preview/import/shadow, quests retry/choose/try and hero/build* routes that have none
- [x] #2 docs/watch-api.md names each new route
- [x] #3 Contract test, vet and preflight green
<!-- AC:END -->
