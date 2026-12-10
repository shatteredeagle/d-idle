---
id: TASK-1490
title: >-
  sorcstall3: why the default Sorceress stalls at clvl 15-16, with 3 table
  candidates
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:33:00Z'
updated_date: '2026-12-02T05:52:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 695000
card: "sorcstall3"
no_milestone: "one-off research card"
branch: agent/sorcstall
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "Docs only. Stall is xp per kill (flat 8-9 kills/min, xp/kill 34 to 11), mana/gold/merc/route not damage; 3 data candidates (energy default first). Read from seed-12 logs; not verified live, no run."
evidence: "docs/research/sorceress-stall-diagnosis-2026-12-02.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Docs only diagnosis from rerun3 and energy trial logs. Done when the doc is committed and queued.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/sorceress-stall-diagnosis-2026-12-02.md written with V/S/U tags and 3 exact data diffs
- [x] #2 checks pass (leakcheck, ownscheck, contracts, backlog)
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
