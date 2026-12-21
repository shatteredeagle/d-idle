---
id: TASK-49101
title: 'routetable: route table checked against the watch mux registrations'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T01:00:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - watch
  - chore
  - lane-api
dependencies: []
priority: medium
ordinal: 47001000
card: "routetable"
no_milestone: "toolkit-independent server card C1 of the native client inventory"
branch: agent/w-routetable
lane: next
verified: offline
evidence: "go test -p 1 -count=1 -run TestRouteTable ./internal/watch ok"
owns:
  - "internal/watch/routetable_test.go"
  - "internal/watch/testdata/routes.tsv"
exclusive: []
contracts: []
result: "offline-verified: TestRouteTable passes (2026-12-20); server-only, nothing live to see."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/watch/testdata/routes.tsv lists every watch route with listener, methods, path and auth class
- [x] #2 a test fails at runtime when a registration is added or removed without a table row
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: TestRouteTable passes (2026-12-20); server-only, nothing live to see.
