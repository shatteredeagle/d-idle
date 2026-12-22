---
id: TASK-75091
title: >-
  slecongate18: should the Andariel level gate stay 18 or drop to the
  SoloLeveling none (owner decision)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T20:56:00Z'
updated_date: '2026-12-19T02:23:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-22
dependencies: []
priority: medium
ordinal: 69030000
card: "slecongate18"
branch: agent/slecongate18
lane: later
lane_note: "resolved 2026-12-20: owner decision 2026-12-18 (TASK-75092) recorded and merged as data; question closed"
verified: offline
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/plandata/actgates.go"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/bot/andplan_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): owner decision 2026-12-18 (TASK-75092) is data and is on main: internal/plandata/actgates.json has level 1 (none) for Paladin and Sorceress Andariel, kitLevel 18 kept; the old lane_note question (keep 18 or drop) is answered. Offline tests green at merge. Original result: Merged, not verified live. Owner decision 2026-12-18 (TASK-75092) as data: the Paladin and Sorceress Andariel level gate is NONE, written as level 1 (0 is rejected by ActGate.check): no hero is ever short of a level. The Paladin retreat settings (requiresRetreat, noRetreatLevel 21) stay as they were by the coordinator's word: with the retreat off the Paladin still wants 21 (today's behaviour). New optional row fields kitLevel and kitLevelMerc (18 for both rows): at quests.andarielGateLevel 0 the boss kit is still shopped from clvl 16, so a clvl 1 hero does not buy it (andarielKitFrom, internal/bot/actgate.go); the plan-fed wall (boss.andarielGateFromPlan) now reads level 1 for the Sorceress and Paladin and keeps its floor knobs (TestFillAndarielPlan updated, andplan_test.go in owns); the knob at its default 11 behaves as before, so on a default build the gate is 11, not none: the question gate 11 or none for default heroes is on the owner list. Necromancer, barbarian and archetype rows unchanged. Tests: TestActGateAndarielLevelNone (Paladin, Sorceress, plus the necromancer row unchanged), TestActGateAndarielLevelKnob (knob 0 not short, knob 11 short); kitplan_test unchanged and passing. Owns widened to actgates.go, actgate.go and actgate_test.go on the coordinator's word. Not done: internal/watch/herostrip_test.go (api lane, a card for the api lane). Earned arm for lane-lab: 5+ Paladin and 5+ Sorceress fresh seeds with quests.andarielGateLevel 0, writes after start 0, look for the Andariel start without a gate_level short and record the clvl at start."
evidence: "go vet and go test -p 1 ./internal/plandata ok on the worker host; go test ./internal/task -run Gate|Andariel ok; internal/bot TestActGateAndarielLevelKnob and TestBossKitIsAskedFromTheActGateLevelWithTheBoardOn, internal/watch TestActGateReasonsMatchTheBossLine fail until patched (owner of those files); cleanup 2026-12-20: internal/plandata/actgates.json on origin/main; go test ./internal/plandata at merge; merge 6cfc7a9bd0 (agent/slecongate18)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/slecon-reconcile-2026-12-18.md (card sleconrec, branch agent/sleconrec). Row 3: internal/plandata/actgates.json:14-15 still gates Andariel at clvl 18; SoloLeveling has no gate; the recert rows pin the knob quests.andarielGateLevel to 0 and the 6140 kill happened at clvl 17 through the board-taps tap (U). NEEDS THE OWNER: keep 18 or drop to none. If dropped: data change, two-class test (Paladin and Sorceress), one earned arm of 5+ Paladin and 5+ Sorceress seeds with writes after start 0 (G1 counts only unspent seeds), recert row note says the tap bypasses the gate. Do not start before the owner decides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 owner decision recorded; if dropped: data change, two-class test, earned arm
<!-- AC:END -->
