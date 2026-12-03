---
id: TASK-1505
title: 'palproof3: Paladin quests+merc uncheated proof seeds 11-13'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T13:26:00Z'
updated_date: '2026-12-02T19:19:00Z'
labels:
  - docs
  - research
milestone: m-26
dependencies: []
priority: medium
ordinal: 701000
card: "palproof3"
branch: agent/palproof3
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "Seeds 11/12/13 of loadout.paladin-quests-fresh ran uncheated, 1200 min, writes after start 0 each, all RED (9 of 14 asserts; Blessed Hammer, Concentration, Holy Shield, Charge, Sisters quest-claimed line). clvl 20/17/20 against baseline 18/17/19, clvl 17 95 to 290 min earlier, 1 death each. Verified by Proving Ground runs on the worker host, no live game instance. Doc: docs/probes/paladin-quests-proof-2026-12-02.md."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: does the quest board plus the free Rogue change the uncheated Paladin picture. Done when: the three-seed proof doc exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 11, 12, 13 of loadout.paladin-quests-fresh run uncheated zero-write
- [x] #2 docs/probes/paladin-quests-proof-2026-12-02.md compares each seed with the baseline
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
