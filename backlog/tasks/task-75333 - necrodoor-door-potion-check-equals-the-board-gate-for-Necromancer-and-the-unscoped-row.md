---
id: TASK-75333
title: 'necrodoor: door potion check equals the board gate for Necromancer and the unscoped row'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T20:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75302
priority: medium
ordinal: 69202000
card: "necrodoor"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21); coordinator 2026-12-21 21:35"
branch: agent/necrodoor
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/boss (TestEncounterDoorPotionLine, TestRestockVisitDoorLineNecroAmazon); effcfg --app 63982604183e; merge 54544b8859 of agent/necrodoor on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
verify: live
verified: offline
result: "merged, not verified live: Andariel door pullMinPotions 6 -> 1 on the Necromancer and unscoped (Amazon, Assassin, Druid) rows as data; Paladin stays 6; hash unchanged 63982604183e"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: Necromancer, Amazon, Assassin and Druid arms with the door row at 1 vs control: Andariel attempts started per arm, deaths per attempt not above the Paladin control"
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/lines_test.go"
  - "internal/boss/yield_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of sorcdoor (TASK-75302). Owner decision D1 made the Andariel board gate none (potions 1) for all seven classes, but internal/boss/encounters.json still has pullMinPotions 6 on the unscoped row (Amazon, Assassin, Druid), the necromancer row and the paladin row; barbarian has no field and sorceress is set to 1 by sorcdoor. This card sets pullMinPotions 1 on the Necromancer row and the unscoped row as data. The Paladin row stays at 6 on purpose: Paladin is the deaths-per-attempt control of the sorcdoor arm group (metric of TASK-75302), so changing it would confound the reading; a later card can graduate it after the reading. No knob, no hash change expected. Test against two builds. Review line 2027-01-04.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: lane-lab: Necromancer, Amazon, Assassin and Druid arms with the door row at 1 vs control: Andariel attempts started per arm, deaths per attempt not above the Paladin control (live check)
<!-- AC:END -->
