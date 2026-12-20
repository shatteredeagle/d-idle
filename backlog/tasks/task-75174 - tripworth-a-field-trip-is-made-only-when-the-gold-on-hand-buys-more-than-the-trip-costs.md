---
id: TASK-75174
title: 'tripworth: a field trip is made only when the gold on hand buys more than the trip costs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T05:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: medium
ordinal: 69092000
card: "tripworth"
branch: agent/board-1220c
lane: parked
lane_note: "SoloLeveling does not hold trips for gold; no measured failure of its rule (owner rule 2026-12-08); code kept on agent/tripworth"
ship: on
evidence: "'trip held: gold < trip cost' log lines; field trips per 1000 kills vs 13.5 baseline"
verified: U
partial: true
partial_reason: "parked 2026-12-20: SoloLeveling does not hold trips for gold and RK6186 ran our own trip rules, so no measured SoloLeveling failure; code kept on agent/tripworth 6cfa9d1a8"
result: "parked, not merged; revive only with a measured failure of the SoloLeveling trip rule (owner rule 2026-12-08)"
owns:
  - "internal/bot/tripcap.go"
  - "internal/bot/tripreturn.go"
  - "internal/bot/triptrigger_test.go"
  - "internal/town"
exclusive: []
contracts: []
knob:
  - "town.tripWorth"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RK6186: 323 field trips cost 948 scrolls (about 265 gold per trip); 151 trips had no scroll and walked home; triggers: low on mana 132, recovery restock at gold ~31 56, 0/1 healing potions 61. Change: a routine (non-emergency) field trip is held while gold < scroll price (if no scroll) + the cheapest item the trigger wants; a mana trip fires only when >=2 potions can be bought; an emergency trip is never held. Thresholds from resource.kitTPGold/kitPotionGold, knob town.tripWorth default 1. internal/bot/goal.go is HOT: any goal.go change goes in the report as a patch for the integrator (lane-bot). Source: lane-bot finding 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: gold 31, no scroll, 0 healing: routine trip held; emergency 0-potion low-life trip still fires
- [ ] #2 Same unit for a Paladin (belt rows differ)
- [ ] #3 Log line 'trip held: gold < trip cost' per held trip
- [ ] #4 LIVE: same replay as brokefarm; field trips per 1000 kills below RK6186's 13.5 with deaths not higher; Unverified until an earned zero-write run
<!-- AC:END -->
