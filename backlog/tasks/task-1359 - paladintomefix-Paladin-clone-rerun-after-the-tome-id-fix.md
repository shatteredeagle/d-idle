---
id: TASK-1359
title: 'paladintomefix: Paladin clone rerun after the tome id fix'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:43:00Z'
updated_date: '2026-11-30T15:06:00Z'
labels:
  - docs
  - research
milestone: m-26
dependencies: []
priority: medium
ordinal: 642000
card: "paladintomefix"
branch: agent/paladintomefix
lane: next
owns:
  - "docs/probes/paladin-tomefix-rerun-2026-11-30.md"
exclusive: []
contracts: []
result: "Tome fix verified in logs (counted above 0, no no-town-portal block); clvl 21/20/22 at 607-734 of 1400 virtual min, stopped for load, not a verdict; writes after start 0; run in the lab (d2d slots), not a live game instance"
evidence: "docs/probes/paladin-tomefix-rerun-2026-11-30.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Run the clone row with the main build incl. tomeid, 3 seeds
- [x] #2 Write docs/probes/paladin-tomefix-rerun-2026-11-30.md
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
