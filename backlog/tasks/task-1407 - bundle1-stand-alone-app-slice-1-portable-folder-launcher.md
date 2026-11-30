---
id: TASK-1407
title: 'bundle1: stand-alone app slice 1, portable folder launcher'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T21:59:00Z'
labels:
  - container
  - feature
dependencies: []
priority: medium
ordinal: 658000
card: "bundle1"
no_milestone: "new initiative (stand-alone app); milestone follows the user's approval of the plan"
branch: agent/bundle1
lane: next
ship: on
evidence: fake-fs and fake-runner tests; new command, no existing default changes
owns:
  - "cmd/didlebundle"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slice 1 of the stand-alone app (research doc standalone-app-2026-11-30). Offline parts only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Portable folder layout and launcher find the bundled d2d and d2bot
- [ ] #2 Game folder validation (1.14d hash, MPQ checks) with fake-fs tests
- [ ] #3 Launcher plan: loopback-only dashboard, tap and bot argv, clean stop order
- [ ] #4 docs/standalone-bundle.md written with V/U tags and slice 2 needs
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
