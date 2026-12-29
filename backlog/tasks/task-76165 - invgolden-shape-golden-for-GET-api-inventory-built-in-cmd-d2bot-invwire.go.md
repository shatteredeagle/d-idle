---
id: TASK-76165
title: 'invgolden: shape golden for GET /api/inventory built in cmd/d2bot/invwire.go'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T19:54:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: low
ordinal: 69519000
card: "invgolden"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: golden gaps"
branch: agent/invgolden
lane: next
verified: U
owns:
  - "cmd/d2bot/invwire_golden_test.go"
  - "internal/watch/testdata/contract"
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A shape golden app-inventory pins GET /api/inventory from the real view builder in cmd/d2bot, not a fake
- [ ] #2 docs/watch-api.md names the golden; go vet and go test of cmd/d2bot green
<!-- AC:END -->
