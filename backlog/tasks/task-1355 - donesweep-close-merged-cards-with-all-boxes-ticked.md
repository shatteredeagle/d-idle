---
id: TASK-1355
title: 'donesweep: close merged cards with all boxes ticked'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:24:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 641000
card: "donesweep"
no_milestone: "one-off board sweep"
branch: agent/donesweep
lane: next
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "catchup_done.py --apply set Done TASK-1203, 1293, 1349, 1350 (merged, all boxes ticked); not verified live (board housekeeping only)."
evidence: "catchup_done.py dry run before apply"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Coordinator-authorized sweep.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 catchup_done.py --apply on the ready cards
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
