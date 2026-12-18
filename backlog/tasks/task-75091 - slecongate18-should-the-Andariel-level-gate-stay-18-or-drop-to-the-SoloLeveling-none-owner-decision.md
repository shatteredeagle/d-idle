---
id: TASK-75091
title: 'slecongate18: should the Andariel level gate stay 18 or drop to the SoloLeveling none (owner decision)'
status: Proposed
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/slecon-reconcile-2026-12-18.md (card sleconrec, branch agent/sleconrec). Row 3: internal/plandata/actgates.json:14-15 still gates Andariel at clvl 18; SoloLeveling has no gate; the recert rows pin the knob quests.andarielGateLevel to 0 and the 6140 kill happened at clvl 17 through the board-taps tap (U). NEEDS THE OWNER: keep 18 or drop to none. If dropped: data change, two-class test (Paladin and Sorceress), one earned arm of 5+ Paladin and 5+ Sorceress seeds with writes after start 0 (G1 counts only unspent seeds), recert row note says the tap bypasses the gate. Do not start before the owner decides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 owner decision recorded; if dropped: data change, two-class test, earned arm
<!-- AC:END -->
