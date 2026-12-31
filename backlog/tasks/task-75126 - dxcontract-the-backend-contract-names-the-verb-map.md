---
id: TASK-75126
title: 'dxcontract: the backend contract names the verb map'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
updated_date: '2026-12-31T16:28:00Z'
labels:
  - docs
  - chore
  - lane-api
milestone: m-8
dependencies: []
priority: medium
ordinal: 69053000
card: "dxcontract"
branch: agent/dxcontract
lane: next
verified: U
owns:
  - "docs/contracts/backend-contract.md"
exclusive: []
contracts:
  - "docs/contracts/backend-contract.md"
result: "Added requirement 'Every d2d verb has a row in the verb map' with one scenario; enforced_by gains internal/d2dctl/verbmap_test.go. Docs only, merged, not verified live."
evidence: "go test -p 1 ./internal/d2dctl -run TestVerbMap ok; tools/contracts/check.py: contracts ok; tools/preflight-local.sh clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 8, NOW, 2 h, Sonnet. The api lane owns the wire contract. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one new requirement: every verb the d2d adapter sends is listed in data/d2dverbs/verbs.json with family, gate and home; a new verb needs its row in the same branch; decision code never sees a verb
- [x] #2 one scenario under it: a new verb without a row fails the verb map test
- [x] #3 enforced_by gains internal/d2dctl/verbmap_test.go; tools/contracts/check.py passes; no Source: user decision line and no Numbers table is touched
<!-- AC:END -->
