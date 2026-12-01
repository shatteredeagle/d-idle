---
id: TASK-1430
title: 'respec1: free respec schema, validation and planner (slice 1, offline)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T03:01:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 667000
card: "respec1"
no_milestone: "slice of respecdesign TASK-1425"
branch: agent/respec1
lane: next
ship: on
evidence: "go test ./internal/leveler ./internal/plandata: TestRespec*"
owns:
  - "internal/leveler/respec.go"
  - "internal/leveler/respec_test.go"
  - "internal/leveler/build.go"
  - "internal/plandata/build-sorceress_fire_normal30.json"
  - "internal/plandata/respec_test.go"
  - "internal/plandata/consistency_test.go"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Schema parse and validation, narrow (Sorceress fire to Blizzard)
- [ ] #2 Planner emits the respec step by clvl, token and lock rule
- [ ] #3 Second build without a respec row is unaffected
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
