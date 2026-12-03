---
id: TASK-1369
title: 'hammernocast: why the Paladin clone never cast Blessed Hammer'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:42:00Z'
updated_date: '2026-11-30T15:07:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 645000
card: "hammernocast"
no_milestone: "one-off diagnosis"
branch: agent/hammernocast
lane: next
owns:
  - "docs/research/hammer-nocast-2026-11-30.md"
exclusive: []
contracts: []
result: "Cause: no Hammer learned; the clone owns Might 11, Smite 2, Zeal 5 and none of Holy Fire, Charge, Holy Bolt, so the v2 plan table refills those first (Hammer about clvl 28). Not a bug or block. Not verified live (log and save read only); no tests, docs only."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs-only diagnosis. Done when the doc names the cause.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the missing Hammer cast stated with sources
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: none, docs only
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: bot logs out1 seed 13 leveler plan lines (Holy Fire at clvl 21, Resist Fire at 22)
- [x] #6 Live-check status stated: not verified live, logs and save read only
<!-- DOD:END -->
