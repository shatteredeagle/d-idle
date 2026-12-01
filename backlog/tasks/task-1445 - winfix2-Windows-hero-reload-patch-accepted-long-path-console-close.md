---
id: TASK-1445
title: 'winfix2: Windows hero reload, patch accepted, long path, console close'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T07:03:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 675000
card: "winfix2"
no_milestone: "follow-up of the windrill2 drill"
branch: agent/winfix2
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/d2bot/"
  - "internal/d2denv/"
  - "docs/standalone-windows.md"
  - "docs/standalone-quickstart.md"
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
- [ ] #1 Hero saved in the engine save folder is found: no new hero over it (tests with a fake folder)
- [ ] #2 Verified patch installer makes a wrong_version folder launchable without --ignore-version
- [ ] #3 didle refuses a too long bundle path on Windows; d2bot stops restarting a d2d that dies at startup
- [ ] #4 Console close skips the walk home and saves at once on Windows
- [ ] #5 Live check on a real Windows PC (hero reload, patch, long path, close)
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
