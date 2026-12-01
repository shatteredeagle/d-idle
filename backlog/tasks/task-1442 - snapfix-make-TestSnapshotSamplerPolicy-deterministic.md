---
id: TASK-1442
title: 'snapfix: make TestSnapshotSamplerPolicy deterministic'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T05:08:00Z'
updated_date: '2026-12-01T05:25:00Z'
labels:
  - bot
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 673000
card: "snapfix"
branch: agent/snapfix
lane: next
owns:
  - "cmd/didlebundle/snapshot_test.go"
exclusive: []
contracts: []
result: "Fixed in the test (After returns nil once ctx is cancelled); old code failed -count=300, new passes; -count=5, package -count=2, -race on the worker host, GOOS=windows vet ok. Not live: unit test only."
evidence: "go test -count=300 -run TestSnapshotSamplerPolicy ./cmd/didlebundle"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: after the last sample cancels the context, the always-ready After channel and ctx.Done raced in select, so the watchdog could sample 3 more times and kill twice. Done when: After offers no tick once cancelled.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test passes -count=5 alone and package -count=2
- [x] #2 -race and GOOS=windows vet clean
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
