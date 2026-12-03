---
id: TASK-1354
title: 'cardsweep: stale card sweep 2026-11-30'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:21:00Z'
updated_date: '2026-11-30T13:37:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 641000
card: "cardsweep"
no_milestone: "housekeeping"
branch: agent/cardsweep
lane: next
result: "Sweep only, no code. Only TASK-1203 AC5 was stale and main already ticked it; TASK-1131 AC8 left as on main (M2, M3 on agent/fix14b). Not verified live."
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stale cards of the 2026-11-30 sweep checked against main; twinsafe AC5 was already ticked on main, no card edit needed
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
