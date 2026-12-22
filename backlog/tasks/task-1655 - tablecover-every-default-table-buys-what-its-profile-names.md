---
id: TASK-1655
title: 'tablecover: every default table buys what its profile names'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T19:50:00Z'
updated_date: '2026-12-18T20:37:00Z'
labels:
  - bot
  - chore
  - lane-bot
  - merged-not-verified
milestone: m-6
dependencies: []
priority: medium
ordinal: 741000
card: "tablecover"
branch: agent/tablecover
owns:
  - "internal/combat/tablecover_test.go"
exclusive: []
contracts: []
result: "Not verified live (offline test). The generic all-seven-class test already sits on main (barbshouts_test.go, gaps since cut by tablewire, drudefault, assfade, deadrows); this card adds TestKnownTableGapsAreExplained: each remaining gap has a reason and an owner, no stale note. Gaps today: Paladin Holy Shield (task-1293, kept on purpose); Sorceress Charged Bolt, Chilling Armor, Shiver Armor (needs card each, one card: drop the profile rows or buy them). Amazon, Assassin, Druid, Barbarian, Necromancer: none. [bclean-verify2 2026-12-20] Closed offline: offline test card: TestKnownTableGapsAreExplained and the all-seven-class table test are the deliverable; nothing to run live."
evidence: "go test -p 1 -run 'TestKnownTableGaps|TestDefaultTableBuys' ./internal/combat"
verified: "offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review gaps 1, 7, 9. Per gap decide: add the skill to the table or delete the dead profile row so the profile says what the hero does (Druid, Paladin Holy Shield, Amazon). Draft test is in the agent/barbshouts branch, file internal/combat/tablecover_test.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Generic test over all seven classes: the fresh default table buys by clvl 30 every skill its combat profile's bands and buff groups name
- [x] #2 Known gaps are an explicit per-class list that may only shrink, each gap owned by a card
- [x] #3 Gaps found by the draft run (agent/barbshouts 1f37f3d3c, before the Barbarian fix): Amazon Jab and Valkyrie; Assassin Fade; Druid Cyclone Armor; Paladin Holy Shield; Sorceress Charged Bolt, Chilling Armor, Shiver Armor; Barbarian Battle Orders, Frenzy, Shout; Necromancer none
<!-- AC:END -->
