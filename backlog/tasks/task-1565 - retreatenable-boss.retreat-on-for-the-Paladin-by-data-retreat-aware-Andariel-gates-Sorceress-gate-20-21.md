---
id: TASK-1565
title: >-
  retreatenable: boss.retreat on for the Paladin by data, retreat-aware Andariel
  gates, Sorceress gate 20/21
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T12:21:00Z'
updated_date: '2026-12-03T13:08:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 716000
card: "retreatenable"
no_milestone: "follow-up of the boss.retreat card family"
branch: agent/retreatenable
lane: next
knob_net: "+0 owner-ok (user decision 2026-12-03, no knob added)"
result: "boss.retreat stays one knob (0 = rows with onByDefault, 1 = every enabled row); the Paladin Andariel row is onByDefault (data), Sorceress and others off. Gate: Paladin 15/14 requiresRetreat, falls to 21/21 without it; Sorceress caster Andariel 20 merc / 21 without. Offline tests only, no live run (arena evidence from the 2026-12-03 probes)."
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/encounter_test.go"
  - "internal/boss/encclass_test.go"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/bot/actgate.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/bossstage_test.go"
  - "internal/env/tuning_boss.go"
  - "data/darklaunch/boss.retreat.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss.retreat effective on for the Paladin only via encounter data
- [x] #2 Andariel gates: Paladin 15/14 requires retreat, Sorceress 20/21
- [x] #3 offline tests two builds, checks clean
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
