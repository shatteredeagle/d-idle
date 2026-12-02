---
id: TASK-1488
title: 'palproof1: Paladin default uncheated Normal30 proof seed'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T05:29:00Z'
labels:
  - docs
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 695000
card: "palproof1"
branch: agent/palproof1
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
- [ ] #1 Seed 12 run uncheated, verdict fields recorded
- [ ] #2 Compared with Sorceress rerun3 and earlier Paladin rows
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
