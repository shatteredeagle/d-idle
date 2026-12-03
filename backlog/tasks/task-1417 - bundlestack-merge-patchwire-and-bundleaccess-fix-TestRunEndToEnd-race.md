---
id: TASK-1417
title: 'bundlestack: merge patchwire and bundleaccess, fix TestRunEndToEnd race'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T23:27:00Z'
updated_date: '2026-11-30T23:46:00Z'
labels:
  - container
  - bug
dependencies: []
priority: medium
ordinal: 661000
card: "bundlestack"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/bundlestack2
lane: next
owns:
  - "cmd/didlebundle/*"
  - "docs/standalone-bundle.md"
  - "docs/standalone-bundle2.md"
  - "backlog/tasks/task-1415 - *"
  - "backlog/tasks/task-1416 - *"
exclusive: []
contracts: []
result: "patchwire (opt-in patch download) and bundleaccess (loopback default, lan/tailscale with token) merged onto main without the stray binary; TestRunEndToEnd race fixed (run waits for the announce goroutine). Offline only, fakes; NOT verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 patchwire and bundleaccess merged, both features kept
- [x] #2 go test -race ./cmd/didlebundle passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: "agent/bundlestack = patchwire + bundleaccess merged (PlanInput keeps Patch and Bind/WatchToken); run() waits for the announce goroutine, fixing the -race failure in TestRunEndToEnd; stray 12 MB didlebundle binary from bundleaccess removed. Fakes/tests only, NOT verified live."
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
