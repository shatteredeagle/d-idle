---
id: TASK-5430
title: 'andykit: Andariel gate chores buy the antidotes the gate checks'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T02:20:00Z'
updated_date: '2026-12-26T07:42:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 735120
card: "andykit"
no_milestone: "found by card sorcearned (TASK-5410) on a fresh earned Sorceress run"
branch: agent/andykit
lane: next
verified: live
ship: on
live_check: "Earned Sorceress andyrecert row (only run 6118 exists, a3f2e9006, RED); success: before the Andariel chunk the gate chores step logs the antidote purchase to the stock (4, or 8 with a merc) and the gate check passes; the grep for antidote in run 6118 found 0 lines"
owns:
  - "internal/task/gate.go"
  - "internal/task/gatechores_test.go"
  - "internal/bot/task.go"
  - "internal/bot/loop.go"
  - "internal/bot/andykit_test.go"
evidence: "lab run level.fresh-andariel-sorc-a Sorceress seed 2711 (worker host, lab d2d d7e6d776, bot 087abf7b2): the tapper started sisters_to_the_slaughter/andariel at clvl 13 (01:29:20 EST); quest.sisters_to_slaughter/chores ran twice, 'ran but is still needed (evidence 2)', the chunk parked 'gave up after 3 tries'. The shop bought no antidote until 02:02 EST (clvl 16 = act gate 18 minus 2, antidotesWanted); the gate (task.bossGates QAndariel, Antidotes 2) opens at the boss floor 10/11. The Paladin seeds of 2026-12-06 were tapped at clvl 18 and never met the gap.; tools/provingground/asserts/evaluate.py (TASK-75879 mechanism row) over night-2026-12-24-AF: PASS on 9 arms, none FAIL; e.g. arm SXA6113 seed 6113 pin a41f6cb6fa (merge is an ancestor, Earned, writes after start 0), count 6, first at virtual minute 351"
result: "The Andariel gate's chores step marks its run with task.WithAntidotes (the gate's count); taskActs.Chores then buys the hero's Andariel antidote stock (antidoteStock: the encounter row, 4 or 8 with a merc) whatever the level. Plain task chores and every other trip keep the old level rule (antidotesWanted = act gate level minus 2). Class-agnostic, no knob, no data. Tests: task TestGateChoresStepAsksForAntidotes, bot TestGateChoresBuyAntidotesBelowTheKitLevel (Sorceress and Paladin; fails on the old code). Not verified live. Cleanup 2026-12-20: stays Verify; no antidote purchase line in the one earned Sorceress log."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Andariel gate checks 2 antidotes from the boss floor (clvl 10/11), the shop buys them only from the act gate level minus 2 (clvl 16), so a hero tapped into Andariel between those levels loops the chores and parks the quest. Done when: the gate's chores buy what the gate checks, tested on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gate chores buy the Andariel antidote stock below the kit level; plain chores unchanged
- [x] #2 Tests in task and bot, Sorceress and Paladin, failing on the old code
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
