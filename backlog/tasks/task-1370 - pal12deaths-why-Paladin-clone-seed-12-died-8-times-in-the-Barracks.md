---
id: TASK-1370
title: 'pal12deaths: why Paladin clone seed 12 died 8 times in the Barracks'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T15:07:00Z'
updated_date: '2026-11-30T15:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 646000
card: "pal12deaths"
no_milestone: "one-off diagnosis of a finished probe run"
branch: agent/pal12deaths
lane: next
owns:
  - "docs/research/pal-seed12-deaths-2026-11-30.md"
exclusive: []
contracts: []
result: "Docs only, not verified live: all 8 seed 12 deaths are in the Barracks at (292,111) during a 60 s wall d2dworld link wait in which the hero idles (same as the Sorceress seed 12 deaths); points-not-spent: ErrBusy counted as a failure, 3 fails freeze the level."
evidence: "paladintomefix out1 seed 12 bot.log: link wait over after 1m0.007s (line 1647 region), death autopsy lines; seed 11 line 93639 points not spent"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Docs-only diagnosis of paladintomefix seed 12 (8 deaths, clvl 20). Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc names where and why seed 12 died, with V/U tags
- [x] #2 Doc says whether it matches the Sorceress Barracks deaths
- [x] #3 Doc records the points-not-spent retry rule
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
