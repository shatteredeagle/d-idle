---
id: TASK-1501
title: 'palproof2: uncheated Paladin proof on main after palroute'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T12:37:00Z'
labels:
  - docs
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 699000
card: "palproof2"
branch: agent/palproof2
lane: next
owns:
  - "docs/probes/"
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
- [ ] #1 Seeds 11, 12, 13 run uncheated zero-write
- [ ] #2 Probe doc compares with baseline and gives verdict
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
