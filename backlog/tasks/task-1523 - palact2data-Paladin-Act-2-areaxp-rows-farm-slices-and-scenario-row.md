---
id: TASK-1523
title: 'palact2data: Paladin Act 2 areaxp rows, farm slices and scenario row'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T02:13:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 709000
card: "palact2data"
no_milestone: "follow-up of palact2"
branch: agent/palact2data
lane: next
owns:
  - "internal/levelplan/"
  - "internal/plandata/"
  - "internal/scenario/"
  - "cmd/d2scenario/"
  - "internal/bot/"
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "docs/research/areamon-act2.md"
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
- [ ] #1 areaxp.csv has Act 2 rows from the emulator population
- [ ] #2 Paladin Act 2 farm slices in levelplan-normal.json as data
- [ ] #3 scenario row loadout.paladin-act2-slices plus golden
- [ ] #4 tests: picker ranks Act 2 for Paladin and Sorceress, Act 1 unchanged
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
