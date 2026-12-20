---
id: TASK-75173
title: 'brokefarm: a hero under the kit line farms the best area it can survive and sell in, not the next quest area'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T05:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69091000
card: "brokefarm"
branch: agent/board-1220a
lane: next
ship: on
evidence: "'route waive fire' lines followed by 'character died' in an area whose admit floor needs the kit (target: none); 'town budget' sell per half hour"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/bot/earlyroute.go"
  - "internal/bot/admission.go"
  - "internal/bot/leveling.go"
  - "internal/admit"
  - "internal/plandata/admission.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6186 (Sorc, main 2f5174bd9, seed 6186) ended RED: route waive fired 62 times and each fire admitted a hero with 0 potions and no scroll to areas 33/34/35 (27 of 43 deaths). Change: under waive the admit View keeps the potion floor of the target area (waive drops the scroll part only; today also the life floor, earlyroute.go:105); the level step then picks a gold-farm area by data until gold+stash >= kitGold or the clock resets. Floors come from admission.json by class family: no area ids or class checks in Go. Source: lane-bot finding 2026-12-20. Done when merged; live check = AC4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: View{Sorc caster, clvl 19, maxLife 138, potions 0, gold 20, no scroll, waived} MayEnter false for the Catacombs rows, true for the field farm row
- [ ] #2 Same unit with a Paladin (melee) archetype row
- [ ] #3 Leveling step test: waived and broke picks the farm area, not the quest area
- [ ] #4 LIVE: replay seed 6186 (main + the five fixes + quests.autoRetryNoCap=1, this branch binary): zero 'character died' in areas 33/34/35 while 'route waive fire' is active, and 'town budget' sell > 0 per half hour after 22:30; Unverified until an earned zero-write run
- [ ] #5 Admit rows for areas 32-35 carry a merc-alive condition and a maxLife floor in admission.json (data, caster/melee family; SME starting point maxLife >= 200-220, UNVERIFIED vs game tables); the step Quest: travelling (Go to Catacombs level 4) is refused below it (20 of 43 RK6186 deaths)
<!-- AC:END -->
