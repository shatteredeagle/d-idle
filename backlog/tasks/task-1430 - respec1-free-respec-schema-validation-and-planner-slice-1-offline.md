---
id: TASK-1430
title: 'respec1: free respec schema, validation and planner (slice 1, offline)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:01:00Z'
updated_date: '2026-12-01T03:47:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 667000
card: "respec1"
no_milestone: "slice of respecdesign TASK-1425"
branch: agent/respec1b
lane: next
ship: on
evidence: "go test ./internal/leveler ./internal/plandata: TestRespec*"
result: "Slice 1 offline: respec schema (difficulty, to, pool, stats, enabled) in leveler.ParseBuild, Build.NextRespec (token, lock, never-go-back), Sorceress fire to Blizzard at clvl 26 data, Paladin unaffected. Tests: go test -p 1 ./internal/leveler ./internal/plandata. Not verified live; no game driver."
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
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: first ON free-respec data and an offline planner (slice 1) so the Sorceress fire table can move to the Blizzard endgame build without a driver yet. Done when: schema, NextRespec and tests pass offline; nothing is wired.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Schema parse and validation, narrow (Sorceress fire to Blizzard)
- [x] #2 Planner emits the respec step by clvl, token and lock rule
- [x] #3 Second build without a respec row is unaffected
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
