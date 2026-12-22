---
id: TASK-1437
title: 'respec4: free respec town chore against fakes (slice 4, offline)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:54:00Z'
updated_date: '2026-12-01T04:40:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-22
dependencies: []
priority: medium
ordinal: 670000
card: "respec4"
branch: agent/respec4
lane: next
ship: on
evidence: go test -p 1 ./internal/bot -run TestRespec
result: "Slice 4 offline: bot.respecStep (town chore after claimStep, goal.go) with the Respecer interface, RespecDeps (nil = inert), store stages BeginRespec/ResetDone/CompleteRespec/MarkRespecMissed/ResumeRespec, points.ClearRespecIntent. Ask once per difficulty, token used by hand recorded done, backoff 3 times then missed, big read-back mismatch holds spending. Tests: go test -p 1 ./internal/bot -run TestRespec. NOT verified live; no live Respecer adapter, no cmd/d2bot wiring."
owns:
  - "internal/bot/respec.go"
  - "internal/bot/respec_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/runner.go"
  - "internal/points/respecclear.go"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the respec needs a town step that performs it. Done when: the chore runs the Akara sequence against fakes and survives a crash at each stage; the live adapter is a later slice.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Town chore after claimStep: token, Akara sequence through an interface, ResetDone, spend with ResolveActive, rebind, store stages
- [x] #2 Ask once per difficulty; token used by hand recorded done; never go back; inert without a respec row
- [x] #3 Tests with fakes: happy path, closed, used by hand, crash at each stage, not locked, second build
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
