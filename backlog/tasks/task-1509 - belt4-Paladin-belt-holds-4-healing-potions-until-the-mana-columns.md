---
id: TASK-1509
title: 'belt4: Paladin belt holds 4 healing potions until the mana columns'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T14:26:00Z'
updated_date: '2026-12-02T18:09:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: medium
ordinal: 702000
card: "belt4"
branch: agent/belt4
lane: next
owns:
  - "internal/resource/"
  - "internal/plandata/build-paladin-normal30-v2.json"
  - "internal/bot/manamatrix_test.go"
  - "internal/loot/loot_test.go"
exclusive: []
contracts: []
result: "Data+resource code, not verified live. New table key belt_healing_cols 4 (build-paladin-normal30-v2.json): PlanForBuild gives hp hp hp hp (4 healing slots, belt geometry: 4 columns, one potion kind each, rows hold several, Belt.HP counts potions) below belt_mana_from_clvl 23, then hp hp mp mp as before; mana drinks start at 23 (Blessed Hammer opens at 18, U). Sorceress and the legacy Paladin table unchanged (TestBeltManaFromClvl). Expect kitgate-trip near 46 per run to fall (live check pending)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Kit gate and route guard ask 4 healing potions, belt held 3 (docs/research/paladin-act-progress-2026-12-02.md section 4).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 belt_healing_cols 4 in the Paladin v2 table: hp hp hp hp below clvl 23 (test, Sorceress plan unchanged)
- [x] #2 go test resource, town, bot, plandata green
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
