---
id: TASK-75091
title: 'slecongate18: should the Andariel level gate stay 18 or drop to the SoloLeveling none (owner decision)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-18T20:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69030000
card: "slecongate18"
branch: agent/slecongate18
lane: waiting-owner
lane_note: "owner decision: keep the Andariel gate at clvl 18 or drop it to none (SoloLeveling)"
verified: U
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Owner decision 2026-12-18 (TASK-75092) implemented as data: Paladin and Sorceress Andariel rows are level 1 (none: no hero is ever short of a level; 0 is rejected by ActGate.check, which is outside owns), the Paladin retreat/no-retreat 21 fields are dropped; necromancer, barbarian and archetype rows unchanged; two-class test TestActGateAndarielLevelNone. Potion item and the game boss floor still apply. Two importer tests (bot actgate_test, kitplan_test) and one watch test need follow-up patches outside owns; the earned arm (5+ Paladin and 5+ Sorceress seeds, writes after start 0) is lane-lab."
evidence: "go vet and go test -p 1 ./internal/plandata ok on the worker host; go test ./internal/task -run Gate|Andariel ok; internal/bot TestActGateAndarielLevelKnob and TestBossKitIsAskedFromTheActGateLevelWithTheBoardOn, internal/watch TestActGateReasonsMatchTheBossLine fail until patched (owner of those files)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/slecon-reconcile-2026-12-18.md (card sleconrec, branch agent/sleconrec). Row 3: internal/plandata/actgates.json:14-15 still gates Andariel at clvl 18; SoloLeveling has no gate; the recert rows pin the knob quests.andarielGateLevel to 0 and the 6140 kill happened at clvl 17 through the board-taps tap (U). NEEDS THE OWNER: keep 18 or drop to none. If dropped: data change, two-class test (Paladin and Sorceress), one earned arm of 5+ Paladin and 5+ Sorceress seeds with writes after start 0 (G1 counts only unspent seeds), recert row note says the tap bypasses the gate. Do not start before the owner decides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 owner decision recorded; if dropped: data change, two-class test, earned arm
<!-- AC:END -->
