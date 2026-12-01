---
id: TASK-1444
title: >-
  windrill2: second Windows drill (20 min run, Task Scheduler, console close,
  long path, patch, reload)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T06:02:00Z'
updated_date: '2026-12-01T07:04:00Z'
labels:
  - docs
  - drill
dependencies: []
priority: medium
ordinal: 674000
card: "windrill2"
no_milestone: "standalone bundle drill, no milestone fits"
branch: agent/windrill2
lane: next
owns:
  - "docs/probes/bundle-windows-drill2-2026-12-01.md"
  - "docs/standalone-quickstart.md"
exclusive: []
contracts: []
result: "Verified live on a real Windows 11 PC (00:58-02:05 EST): 22 min run RSS +17.6 percent and clean stop saves the hero; Task Scheduler start works (direct and conhost --headless); console close and Task End lose the hero since the last save; long path fails at 245 chars (d2d STATUS_NAME_TOO_LONG), ok at 225; downloaded patch is read by d2d (hash verified) but the launcher still needs --ignore-version; hero reload FAILS on Windows (HasSave ignores Documents My Games d2d save, new hero created), works with a workaround; hard kill loses progress since last save. PC cleaned."
evidence: "docs/probes/bundle-windows-drill2-2026-12-01.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bundle built from agent/winfix and run on a real Windows 11 PC: 20 min run, Task Scheduler launch, console close, long-path unzip, patch download, hero reload
- [x] #2 Every item has PASS/FAIL/UNKNOWN with evidence in docs/probes/bundle-windows-drill2-2026-12-01.md and the PC is clean
- [x] #3 docs/standalone-quickstart.md says where d2d saves heroes on Windows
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
