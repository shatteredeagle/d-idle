---
id: TASK-74542
title: >-
  barbdead: Barbarian Leap Attack move row: buy it or drop it (new -v2 file if
  table)
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-15T05:13:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68817000
card: "barbdead"
branch: agent/deadrows
lane: parked
verified: U
evidence: "offline plandata/combat tests per the card; no earned run exists for this class ; earlier: offline plandata/combat tests per the card; no earned run exists for this class ; earlier: merged via queue #3330 (commit ff6beff, 2026-12-15); not verified live"
lane_note: "Live check waits for the class to open: the first class green in Act 1 opens the freeze for the other classes (Paladin first; Barbarian/third class frozen, AGENTS.md Freeze). Offline: plandata/combat tests pass."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/move_test.go"
  - "internal/plandata/"
exclusive: []
contracts: []
result: "dropped the Leap Attack move row from the default barbarian profile (smaller than a -v2 table, no freshBuild wiring, Freeze holds a second weapon; the frenzy and whirlwind builds keep their rows); merged, not verified live | Cleanup 2026-12-20 (bclean-verify7): Barbarian Leap Attack row drop: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md) | Cleanup 2026-12-20 (bclean-verify7): Barbarian Leap Attack row drop: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: research T3b (docs/research/default-tables-five-classes-2026-12.md). The second one-hand weapon (T3) is HELD under the Freeze (owner popup 2026-12-14) and has no card. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the Barbarian profile has no move row for a skill the table never buys (buy Leap Attack in a -v2 table, or drop the row; say which and why)
- [x] #2 tablecover test passes
<!-- AC:END -->
