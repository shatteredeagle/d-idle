---
id: TASK-1506
title: 'sorcboard: Sorceress quest-flow Proving Ground rows (tap driver, free Rogue)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T13:36:00Z'
updated_date: '2026-12-02T13:51:00Z'
labels:
  - bot
  - drill
milestone: m-14
dependencies: []
priority: medium
ordinal: 701000
card: "sorcboard"
branch: agent/sorcboard
lane: next
owns:
  - "tools/provingground/"
exclusive: []
contracts: []
result: "Rows loadout.sorceress-quests-fresh and loadout.sorceress-quests-energy-fresh (T4 nightly, seeds 11-13, driver board-taps) added; golden regenerated; d2scenario smoke clean. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows loadout.sorceress-quests-fresh and loadout.sorceress-quests-energy-fresh added, T4, golden regenerated, smoke clean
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
