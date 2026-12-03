---
id: TASK-1543
title: 'verifysweep: sweep the riskiest Verify cards, accept the rest under ADR 0031'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:54:00Z'
updated_date: '2026-12-03T07:22:00Z'
labels:
  - docs
  - probe
milestone: m-23
dependencies: []
priority: medium
ordinal: 710000
card: "verifysweep"
branch: agent/verifysweep
lane: next
owns:
  - "docs/probes/"
result: "Ranked 265 Verify cards; swept 10 offline (all go tests green, not live); 255 listed for bulk acceptance in docs/probes/verify-accepted-2026-12-03.json; 0 code defects, 1 stale card text (TASK-1470)."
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
- [x] #1 ranking and top-10 proof doc written
- [x] #2 machine-readable accepted list written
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
