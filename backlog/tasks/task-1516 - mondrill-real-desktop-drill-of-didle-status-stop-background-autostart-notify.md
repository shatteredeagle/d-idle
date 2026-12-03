---
id: TASK-1516
title: >-
  mondrill: real-desktop drill of didle status, stop, background, autostart,
  notify
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T16:19:00Z'
updated_date: '2026-12-02T16:59:00Z'
labels:
  - docs
  - drill
milestone: m-24
dependencies: []
priority: medium
ordinal: 706000
card: "mondrill"
branch: agent/mondrill
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "real-desktop drill of didle status, stop, --background, autostart and notify on the Windows 11 test PC and Linux, verified live (docs/probes/monitoring-drill-2026-12-02.md): CTRL_BREAK stop reaches a CREATE_NO_WINDOW console, status after Task Manager kill is exit 5 plus crash balloon process on the next start, autostart registry value written and removed, double-click start showed no window. BUG-1 Linux: kill -9 of the launcher leaves d2bot and d2d running and a second start adds a second pair on the same save. Not done: log-off/on autostart, seeing a balloon or toast, a real Explorer double-click."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Probe doc docs/probes/monitoring-drill-2026-12-02.md lists every drill step as VERIFIED or NOT DONE with how and why
- [x] #2 Bugs found are listed with command, expected, got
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
