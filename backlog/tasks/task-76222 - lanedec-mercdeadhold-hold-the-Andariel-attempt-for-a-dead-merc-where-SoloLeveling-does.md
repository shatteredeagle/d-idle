---
id: TASK-76222
title: 'lanedec-mercdeadhold: hold the Andariel attempt for a dead merc where SoloLeveling does'
status: Done
assignee:
  - user
created_date: '2026-12-31T13:32:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-16
dependencies: []
priority: high
ordinal: 69546000
card: "mercdeadhold"
serves: "bot-pilot"
branch: agent/board-1231
lane: next
verified: offline
result: "Owner decision 2026-12-31: a dead merc HOLDS the act boss attempt in exactly the cases where SoloLeveling holds for it (amends the 2026-12-06 direction in internal/bot/actgate.go gateOverWall: dead merc never holds by itself); where SoloLeveling does not hold, the 2026-12-06 rule stands. Implementation is a lane-bot card; the SL cases come from lane-hero's SoloLeveling-vs-ours Barbarian table and the SoloLeveling source."
evidence: "owner answer in the coordinator chat 2026-12-31 ('Hold for dead merc where SL does'); no code, no ADR"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Barbarian G1 failed twice; one study arm overrode the boss gate 173 times with 0 potions and a dead merc. The potion half shipped (andgatehold TASK-76200); the merc half contradicted the 2026-12-06 owner direction and needed the owner. Done when: the answer is in result:. Coordinator-owned decision card, no code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date
<!-- AC:END -->
