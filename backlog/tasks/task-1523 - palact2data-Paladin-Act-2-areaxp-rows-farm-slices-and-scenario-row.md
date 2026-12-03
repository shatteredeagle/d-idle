---
id: TASK-1523
title: 'palact2data: Paladin Act 2 areaxp rows, farm slices and scenario row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T02:13:00Z'
updated_date: '2026-12-03T05:11:00Z'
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
result: "Act 2 areaxp rows (V emulator population, 12 seeds), 6 Paladin Act 2 farm slices in levelplan-normal.json, trigger.acts in scenarios, row loadout.paladin-act2-slices plus golden; picker test over Paladin and Sorceress; 120 Act 1 picks identical to before. Poverty and home-reach rules now also read class plan steps (internal/bot, the no-potion floor test needed it). Whole repo vet and short tests on the worker host: green after the tier row. Not run live (U)."
evidence: "internal/bot TestLevelPlanAct2Pick; docs/research/areamon-act2.md"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Paladin plan had no Act 2 step to pick (docs/research/paladin-act2-diagnosis-2026-12-02.md). Done when: Act 2 XP rows and Paladin Act 2 slices exist as data, Acts [1,2] can be set from a scenario, and the picker ranks Act 2 with Act 1 unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 areaxp.csv has Act 2 rows from the emulator population
- [x] #2 Paladin Act 2 farm slices in levelplan-normal.json as data
- [x] #3 scenario row loadout.paladin-act2-slices plus golden
- [x] #4 tests: picker ranks Act 2 for Paladin and Sorceress, Act 1 unchanged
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
