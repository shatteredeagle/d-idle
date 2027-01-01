---
id: TASK-948
title: 'epic-normal: Normal difficulty complete (Acts I to V)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-26T03:05:00Z'
labels:
  - bot
  - feature
  - T4
milestone: m-22
dependencies: []
priority: low
ordinal: 449000
card: "epic-normal"
owns:
  - "docs/epics/epic-normal.md"
exclusive: []
contracts: []
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Difficulty epic: Normal is the current target (docs/decisions.md Current truth). Rolls up epic-act1..5 plus the class epics. Done when: all five act epics Done, the T4 acceptance (24 h unattended, Andariel dead, Act 2 entered, writes after start 0) passes, then Baal killed uncheated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 epic-act1 to epic-act5 are Done.
- [ ] #2 T4 acceptance passes: a fresh uncheated character plays 24 h unattended on d2d and clears Act 1, writes after start 0 (docs/decisions.md Current truth, ADR 0015 as amended).
- [ ] #3 A fresh uncheated hero reaches Baal's death in Normal on d2d (Act 5), writes after start 0.
- [ ] #4 At least two classes have completed Normal (epic-class-* criterion f).
- [ ] #5 Normal-difficulty floors (docs/difficulty.md) agree with measured drills.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: valid long-range rollup; Acts 3 to 5 are frozen, so it cannot close before the freeze lifts; lane later. Epic rollup: lane-agnostic, no lane label (owner decision 2026-12-17, docs/backlog-howto.md Code lanes).
<!-- SECTION:NOTES:END -->
