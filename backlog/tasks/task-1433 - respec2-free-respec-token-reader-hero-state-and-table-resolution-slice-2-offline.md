---
id: TASK-1433
title: >-
  respec2: free respec token reader, hero state and table resolution (slice 2,
  offline)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:18:00Z'
updated_date: '2026-12-01T04:40:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-22
dependencies: []
priority: medium
ordinal: 668000
card: "respec2"
branch: agent/respec2b
lane: next
ship: on
evidence: "go test -p 1 ./internal/points ./internal/leveler ./internal/d2: TestRespec*, TestAutoAllocFollowsActiveTable"
result: "Slice 2 offline: quest word 41 token reader (d2.ReadRespecToken, fallback probe interface), hero file activeTable/freeRespecs/respecIntent with restart resume, leveler.ResolveActive used by buildFor, the allocator and the Points page. Tests: go test -p 1 ./internal/points ./internal/leveler ./internal/d2. Not verified live; Akara click step not built."
owns:
  - "internal/d2/respectoken.go"
  - "internal/d2/respectoken_test.go"
  - "internal/points/respecstate.go"
  - "internal/points/respecstate_test.go"
  - "internal/points/store.go"
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
  - "internal/points/desk.go"
  - "internal/leveler/respec_active.go"
  - "internal/leveler/respec_active_test.go"
  - "internal/leveler/respec_buildfor_test.go"
  - "internal/leveler/leveler.go"
  - "cmd/d2bot/autoallocwire.go"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quest word 41 token reader, fake-tested, fallback probe interface
- [x] #2 Hero file freeRespecs, activeTable, respecIntent with load/save and crash-restart tests
- [x] #3 buildFor, allocator and Points page resolve activeTable through After; second build unaffected
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
