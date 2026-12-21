---
id: TASK-75173
title: >-
  brokefarm: a hero under the kit line farms the best area it can survive and
  sell in, not the next quest area
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T05:01:00Z'
updated_date: '2026-12-20T07:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69091000
card: "brokefarm"
branch: agent/brokefarm
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/admit ./internal/bot (TestBrokeWaivedHeroIsRefusedTheCatacombsAndMayFarm, TestCatacombsRowAdmitsAFitHero, TestBrokeWaivedHeroFarmsAFieldNotTheQuestArea, TestBestFarmPicksTheRichestOpenArea); live: 'route waive fire' lines followed by 'character died' in an area whose admit floor needs the kit (target: none); 'town budget' sell per half hour; cleanup 2026-12-20: kept Verify, AC4 live check does NOT pass as read: RK6186C (pin 58da71a73 with brokefarm) logs 45 deaths in areas 33-35 of 65 and 54 waive fires; RK6174C 145 of 171; RK6177C 70 of 82. Not correlated by time window, so U."
verified: U
result: "merged, not verified live (AC4 open). Owner 2026-12-20: follow SoloLeveling; its source (Scripts/andariel.js, Globals.js; also Kolbot-SoloPlay) has no life, merc or resist check before Andariel, so the row act1_cathedral_catacombs asks only level 11 (U-source: doc A13, not found in SoloPlay source) and one healing potion, no scroll; the SME 210 life and merc floors were removed (they stay running as the non-SoloLeveling test in RK6186B). Ours and measured (RK6186: 62 waiver fires, 43 deaths): the waiver drops only the scroll, a broke hero farms the richest open field (bestFarm). Owns widened by the coordinator for act2floors_test.go, release/gates.json (config_hash 1d235082bb10 then 385db08577b8), routeguard.go and internal/reach/known_flags.txt (shrunk back). Open follow-up: the level 11 floor and the kit number vs SoloPlay source; RK6186B partial deaths by area at 01:27: 8 deaths, areas 3,7x3,9,10,23,29 (none in 32-37 yet)."
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/admission.go"
  - "internal/bot/leveling.go"
  - "internal/admit"
  - "internal/plandata/admission.json"
  - "internal/plandata/act2floors_test.go"
  - "release/gates.json"
  - "internal/bot/routeguard.go"
  - "internal/reach/known_flags.txt"
exclusive: []
contracts: []
lane_note: "needs-triage: are the area 33-35 deaths inside the waive-active windows? If yes the card reopens (admit rows for 32-35 did not stop them)."
live_check: "Seed 6186 replay: zero \"dead\" in areas 33/34/35 while \"route waive fire\" is active, and \"town budget\" sell > 0 per half hour after 22:30."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6186 (Sorc, main 2f5174bd9, seed 6186) ended RED: route waive fired 62 times and each fire admitted a hero with 0 potions and no scroll to areas 33/34/35 (27 of 43 deaths). Change: under waive the admit View keeps the potion floor of the target area (waive drops the scroll part only; today also the life floor, earlyroute.go:105); the level step then picks a gold-farm area by data until gold+stash >= kitGold or the clock resets. Floors come from admission.json by class family: no area ids or class checks in Go. Source: lane-bot finding 2026-12-20. Done when merged; live check = AC4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit: View{Sorc caster, clvl 19, maxLife 138, potions 0, gold 20, no scroll, waived} MayEnter false for the Catacombs rows, true for the field farm row
- [x] #2 Same unit with a Paladin (melee) archetype row
- [x] #3 Leveling step test: waived and broke picks the farm area, not the quest area
- [ ] #4 LIVE: replay seed 6186 (main + the five fixes + quests.autoRetryNoCap=1, this branch binary): zero 'character died' in areas 33/34/35 while 'route waive fire' is active, and 'town budget' sell > 0 per half hour after 22:30; Unverified until an earned zero-write run
- [x] #5 Admit rows for areas 32-35 carry a merc-alive condition and a maxLife floor in admission.json (data, caster/melee family; SME starting point maxLife >= 200-220, UNVERIFIED vs game tables); the step Quest: travelling (Go to Catacombs level 4) is refused below it (20 of 43 RK6186 deaths)
<!-- AC:END -->
