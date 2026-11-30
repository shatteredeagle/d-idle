---
id: TASK-1411
title: 'sorcnew: Sorceress proof run on the new build (sorcstd table, seed 12)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-11-30T22:49:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: medium
ordinal: 659000
card: "sorcnew"
no_milestone: "follow-up of the sorceress proof"
branch: agent/sorcnew
lane: next
verify: live
owns:
  - "docs/probes/sorceress-newbuild-2026-11-30.md"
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
- [ ] #1 Run armed (waiter, 23:00 EST, seed 12, nice 19) and the resume checklist written
- [ ] #2 After the run: writes after start 0, clvl, deaths, points not spent, plateau and Barracks link-wait lines recorded in the doc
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
