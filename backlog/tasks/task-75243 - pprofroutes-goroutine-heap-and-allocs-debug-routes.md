---
id: TASK-75243
title: 'pprofroutes: goroutine, heap and allocs debug routes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T01:01:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69134000
card: "pprofroutes"
no_milestone: "small debug addition"
branch: agent/pprofroutes
lane: next
ship: on
evidence: "go test ./internal/watch TestProfilerPprofRoutes, TestRouteTable; merge 37260e60c7 of agent/pprofroutes on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
result: merged, not verified live (offline handler tests only; needs D2BOT_PPROF_HTTP=1 on a real bot)
verified: U
owns:
  - "internal/watch/pprofapi.go"
  - "internal/watch/pprofapi_test.go"
  - "docs/watch-api.md"
  - "internal/watch/testdata/routes.tsv"
exclusive: []
contracts:
  - "docs/watch-api.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Additive. Only mounted with D2BOT_PPROF_HTTP=1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET goroutine, heap, allocs behind the cpuprofile gate
- [x] #2 tests for 401, 403, 405, 400, 200
- [x] #3 docs/watch-api.md lists the debug routes
<!-- AC:END -->
