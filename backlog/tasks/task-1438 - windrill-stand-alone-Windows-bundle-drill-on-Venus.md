---
id: TASK-1438
title: 'windrill: stand-alone Windows bundle drill on Venus'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T04:00:00Z'
labels:
  - docs
  - drill
dependencies: []
priority: medium
ordinal: 670000
card: "windrill"
no_milestone: "standalone bundle drill, no milestone fits"
branch: agent/windrill
lane: next
owns:
  - "docs/probes/bundle-windows-drill-2026-12-01.md"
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
- [ ] #1 Bundle built (cross-compiled) and the fork Windows d2d artifact used
- [ ] #2 Drill checklist run on a real Windows 11 PC, every item pass/fail with evidence
- [ ] #3 Everything created on the drill PC removed, stated in the doc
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
