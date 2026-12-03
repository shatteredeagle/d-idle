---
id: TASK-1488
title: 'palproof1: Paladin default uncheated Normal30 proof seed'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:29:00Z'
updated_date: '2026-12-02T10:54:00Z'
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
result: "Not verified live (lab d2d Proving Ground, no game instance). Seeds 11/12/13: clvl 18/17/19, deaths 1/1/0, writes after start 0, all RED on late skills; 0 of 3 green, not solid."
evidence: "docs/probes/paladin-uncheated-proof-2026-12-02.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: one honest uncheated Paladin proof of the default Normal30 plan. Done when: seeds 11/12/13 of loadout.paladin-example-fresh run with writes after start 0 and recorded in docs/probes/paladin-uncheated-proof-2026-12-02.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 11, 12, 13 run uncheated, verdict fields recorded
- [x] #2 Compared with Sorceress rerun3 and earlier Paladin rows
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
