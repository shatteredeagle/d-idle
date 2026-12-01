---
id: TASK-1420
title: 'bundledrill: first no-Docker run of the Linux portable bundle'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T23:57:00Z'
updated_date: '2026-12-01T04:57:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 662000
card: "bundledrill"
no_milestone: "standalone app slice 3 drill"
branch: agent/bundledrill2
result: "Drill ran 2026-11-30 23:00 to 23:33 EST (rc=0), verified live: 20 min play level 1 to 4, restart restores the save, d2bot --managed restarted a killed d2d in 5 s, game folder unchanged (game.diff empty), loopback dashboard, max d2d RSS 669 MB. UNKNOWN: d2d/lib need, LAN token, real patch download (not exercised). See docs/probes/bundle-drill-2026-11-30.md"
lane: next
owns:
  - "docs/probes/bundle-drill-2026-11-30.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bundle assembled with didlepack from the fork binary; didle --check, wizard and real start run
- [x] #2 Hero in town, 20 minute play, stop, restart restores the save
- [x] #3 Open questions answered with V/U tags in the probe doc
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
