---
id: TASK-414
title: 'levelplan3: level plan v3 as per-class data (XP table, survival gates, sim)'
status: Done
assignee:
  - pro-runner
created_date: '2026-11-14T11:59:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 251000
card: "levelplan3"
verified: live
owns:
  - "internal/levelplan"
  - "internal/plandata/levelplan-normal.json"
  - "docs/plan/data/levelplan-normal.json"
  - "docs/levelplan3.md"
  - "internal/plandata/boss_levels.go"
  - "internal/bot/plan.go"
  - "internal/bot/levelplan3_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/resource.go"
  - "internal/plandata/plandata_test.go"
  - "internal/plandata/boss_levels_test.go"
  - "data/campaign/normal.json"
  - "internal/campaign/campaign_test.go"
  - "internal/task/guided_test.go"
  - "internal/boss/types.go"
  - "internal/boss/run.go"
  - "internal/boss/boss_test.go"
  - "internal/boss/fake_test.go"
  - "internal/combat/fighter.go"
  - "cmd/d2bot/boss.go"
  - "cmd/bossrun/adapter.go"
  - "docs/levelplan.md"
  - "internal/watch/testdata/campaign"
exclusive: []
contracts: []
result: "VERIFIED LIVE 2026-12-29 (Earned run, level.fresh-act2 Paladin seed 129465, pin 5abf9befd2, Earned per lane-lab, writes after start 0, out ~/.cache/andyrecert/exp-e1-fresh-2026-12-29/level.fresh-act2-129465): 956 'level plan: clvl N -> area' lines; windows match docs/levelplan3.md; clvl 6 at 60.9 min against the plan's 60 (log lines 12661, 26345, 32686, 55810; lane-bot re-read)."
lane: "next"
live_check: "compare the newest row of docs/probes/firsthour.md (fresh Paladin, 60 realtime minutes, shipping engine, writes after start 0) with the 60-minute XP predicted by docs/levelplan3.md; success = measured clvl within one level of the plan; earned drain night (tools/night.sh, andyrecert row, writes after start 0), close rule section 4 of docs/probes/verify-matrix-2026-12-17.md"
evidence: "bot log of run 129465 lines 12661/26345/32686/55810, read by lane-bot"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

User go 2026-11-14: rewrite the leveling plan guided by kolbot-SoloPlay, the AREAMON XP table and the boss/hitrec survival limits. Done when the plan is data, tested offline and wired for the Paladin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Level plan v3 data: ordered farm and quest slices per class (Paladin active; Barbarian, Sorceress rows), entry/exit clvl, areas, way in, merc and kit gates
- [x] #2 Validity tests: area ids exist, bands monotone, no gap (with and without merc), entry < exit, quest slices name spine chapters, unknown class errors
- [x] #3 Simulation over the AREAMON XP table: predicted XP at 60/120/240 min; old plan reproduces the AREAMON model within 15 percent
- [x] #4 Bot Pick uses the active class plan (Paladin); other classes keep progression-normal.json
- [x] #5 Boss findings: B1 melee heroes do not kite Andariel; B2/B3 Smith and Andariel floors in data; B4 Countess listed for the task owner
- [x] #6 docs/levelplan3.md with V/S/I/U tags and kolbot deviations
- [x] #7 Live check: one measured fresh Paladin hour against the predicted 60-minute XP
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): newest row of docs/probes/firsthour.md is 2026-11-14 (build 0.0.261113174258, clvl 5 at 60 min, floor met, target 7), an old engine and not a shipping-engine writes-0 row; no fresh 60-minute row exists to compare against docs/levelplan3.md; stays Verify
