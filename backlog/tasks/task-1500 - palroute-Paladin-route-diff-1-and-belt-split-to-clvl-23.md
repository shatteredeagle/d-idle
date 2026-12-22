---
id: TASK-1500
title: 'palroute: Paladin route diff 1 and belt split to clvl 23'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T11:56:00Z'
updated_date: '2026-12-02T12:30:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies:
  - TASK-1492
priority: medium
ordinal: 698000
card: "palroute"
branch: agent/palroute
lane: next
owns:
  - "internal/plandata/"
  - "internal/resource/"
  - "internal/bot/palroute_test.go"
  - "internal/bot/levelplateau_test.go"
  - "docs/plan/data/potions-belt.json"
  - "cmd/d2bot/class_test.go"
  - "cmd/d2bot/hotkeydrift_test.go"
  - "internal/agency/testdata/agreement.json"
  - "internal/combat/classdata/profiles.json"
  - "internal/leveler/"
  - "internal/power/skilldamage_test.go"
  - "tools/provingground/golden/"
  - "backlog/tasks/task-1492 - paldiffs-Paladin-default-plan-data-diffs-from-the-veteran-review.md"
exclusive: []
contracts: []
result: "Data only, not verified live. Paladin catacombs_late areas [36,35,34,33], forgotten_cellars exit 24 to 22 (other classes' rows unchanged, test TestPaladinRouteDiff1); paladin-normal30-v2 belt_mana_from_clvl 18 to 23, potions-belt.json split 13-22 / 23-30. Candidate 2 left out: it needs Andariel without a merc or poison resist and has no Act 2 slice in the paladin list (untested rows), the doc rates it the largest failure variance and it may be stopped by boss.andarielHold. Build-specific: all of it is the Paladin plan row and the v2 table; data lives in levelplan-normal.json and build-paladin-normal30-v2.json. Flip asserts for the re-proof: share of clvl 15+ minutes in areas 4,5,6 at or below 20 percent (baseline 49 / 36), clvl 19 by minute 800 on seed 13 (baseline 1024), deaths at most 2."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the Paladin pace diagnosis (docs/research/paladin-pace-diagnosis-2026-12-02.md) shows 36 to 63 percent of clvl 15+ minutes in 60 to 165 xp/min fields; candidate 1 adds Catacombs 1 and the Cathedral, and the belt split moves to clvl 23 so the route guard keeps 3 healing columns. Done when: plan data, belt data and tests agree and the Paladin re-proof can run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 levelplan-normal.json Paladin catacombs_late areas [36,35,34,33], forgotten_cellars exit 22, other classes unchanged (test)
- [x] #2 belt_mana_from_clvl 23 in the v2 table, potions-belt.json split 13-22 / 23-30, tests updated
- [x] #3 Candidate 2 left out and the reason stated in the result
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
