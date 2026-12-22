---
id: TASK-1367
title: 'sorcfloor: Sorceress cloister/jail entry 18 and one more Frost Nova'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:33:00Z'
updated_date: '2026-11-30T16:22:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 645000
card: "sorcfloor"
no_milestone: "small data fix from a d2-sme review"
branch: agent/sorcfloor
lane: next
ship: on
evidence: "next Sorceress cold run: life lost per second and potion count at each flee"
owns:
  - "internal/plandata/progression-normal.json"
  - "internal/plandata/build-sorceress_normal30.json"
  - "internal/plandata/sorcnormal30_test.go"
  - "internal/plandata/sorcfrost_test.go"
  - "internal/bot/cloisterfloor_test.go"
  - "internal/leveler/early_test.go"
  - "internal/bot/levelplateau_test.go"
  - "internal/bot/plan_test.go"
  - "tools/levelsim/data/areas.csv"
exclusive: []
result: "EXP (also tools/levelsim/data/areas.csv plan rows for areas 27 and 29 re-derived from plandata), not verified live; confirm with the next Sorceress cold run: life lost per second and potion count at each flee. Data: progression-normal.json Outer Cloister (27) and Jail 1 (29) enter 18 for casters, melee_enter_clvl keeps 12/13, leave 18; sorceress_normal30 clvl 15 point Ice Blast -> Frost Nova. Left alone: Catacombs rows (enter 13-14), Paladin levelplan jail row (11-14) and inactive Sorceress levelplan jail row (monotone check), Barracks has no row."
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

d2-sme review of docs/research/sorc-clvl16-plateau.md finding 3 (EXP). Done when the tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Outer Cloister and Jail 1 caster entry is 18, melee keep their entries
- [x] #2 one more Frost Nova point at clvl 15 in sorceress_normal30
- [x] #3 plan tests for clvl 15-17 vs 18, two classes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
