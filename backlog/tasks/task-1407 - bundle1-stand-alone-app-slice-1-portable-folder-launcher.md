---
id: TASK-1407
title: 'bundle1: stand-alone app slice 1, portable folder launcher'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T21:59:00Z'
updated_date: '2026-11-30T23:08:00Z'
labels:
  - container
  - feature
dependencies: []
priority: medium
ordinal: 658000
card: "bundle1"
no_milestone: "new initiative (stand-alone app); milestone follows the user's approval of the plan"
branch: agent/bundle1b
lane: next
ship: on
evidence: fake-fs and fake-runner tests; new command, no existing default changes
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "New command cmd/didlebundle (the didle launcher) with doc docs/standalone-bundle.md: bundle layout check, 1.14d game-folder check over fs.FS, loopback-only plan for d2dview and d2bot --managed, supervisor with bot-first stop order, single-instance lock. 25 unit tests with fake fs and fake runner pass (also -race); NOT verified live: no real d2bot, d2dview or d2d was started, no game run."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slice 1 of the stand-alone app (research doc standalone-app-2026-11-30). Offline parts only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Portable folder layout and launcher find the bundled d2d and d2bot
- [x] #2 Game folder validation (1.14d hash, MPQ checks) with fake-fs tests
- [x] #3 Launcher plan: loopback-only dashboard, tap and bot argv, clean stop order
- [x] #4 docs/standalone-bundle.md written with V/U tags and slice 2 needs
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
