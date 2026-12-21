---
id: TASK-74544
title: 'assfade: Assassin default table buys 1 Fade point at clvl 18 (new -v2 file)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-15T05:14:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 68819000
card: "assfade"
branch: agent/tablesplan
lane: parked
verified: U
evidence: "offline plandata/combat tests per the card; no earned run exists for this class ; earlier: offline plandata/combat tests per the card; no earned run exists for this class ; earlier: merged via queue #3328 (commit 7cbf5bf, 2026-12-15); not verified live"
result: "merged, not verified live: assassin_fireblast_normal30-v2 (1 Fade point at clvl 18 instead of a Wake of Fire point) is the fresh Assassin table via freshBuild (card tablewire); old table stays; data in internal/plandata; plandata tests and TestBuildTablesConsistent pass | Cleanup 2026-12-20 (bclean-verify7): Assassin v2 table: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md) | Cleanup 2026-12-20 (bclean-verify7): Assassin v2 table: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md)"
lane_note: "Live check waits for the class to open: the first class green in Act 1 opens the freeze for the other classes (Paladin first; Barbarian/third class frozen, AGENTS.md Freeze). Offline: plandata/combat tests pass."
owns:
  - "internal/plandata/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: research T5, one-row change with a clear legal check. Proposed to the owner in the research doc question 3 (owner 2026-12-15: no objection). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an assassin_fireblast_normal30-v2 build file adds 1 Fade point at clvl 18 or later (Quickness is already bought), with its goal file and golden rows, wired through freshBuild
- [x] #2 internal/plandata tests and TestBuildTablesConsistent pass
<!-- AC:END -->
