---
id: TASK-75512
title: 'sorcdoor1: Fire Ball Sorceress ND6110 never reached Andariel in 4000 game minutes: 9 deaths and door loops in Catacombs Level 1, 256 new games'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T06:26:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69284000
card: "sorcdoor1"
no_milestone: "found by an earned lab run, related to the door bench"
branch: agent/board-1223b
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "not started: card only. Study 2026-12-23 (docs/probes/sorcdoor1-cause-2026-12-23.md): gatedoor.go is NOT the cause; the door lines were symptoms. Cause: the caster life-100 floor on the underground_passage road kept the hero out of the Catacombs road (first 48% of the run), plus the tapper stopping at minute 940. Floor/table choice is an OWNER decision, not yet made."
owns:
  - "internal/nav/gatedoor.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: earned row level.fresh-andariel-sorc-b seed 6110 (Fire Ball, main tip 1c2f70fda2, engine e882f88b, writes after start 0, build sololeveling_sorceress_leveling) ended VOID: no boss decision for Andariel in 4000 game minutes. Journal summary from ~/.cache/andyrecert/night-2026-12-18-L/SXND6110/level*/out/*bot.log.zst: last minute line age 3999, clvl 21, 25312 kills, 16 deaths (9 in Catacombs Level 1, 3 in Stony Field, 2 in Cave Level 1), 256 newgame relaunches (relaunchBy chicken=1,newgame=256,savepoint=249), goal reach_level, step 'Fighting in Catacombs Level 1'. The boss was allowed: 293 'act gate met over the margin wall: the boss may start' lines (last: short of potions, hard fight, risky), but only one boss run happened (Blood Raven, killed) and none on Andariel. Door symptoms in the same log: 925 'nav: the gate is cut off by a door, opening it', 684 'nav: obstacle on the way to the gate: a door', 118 kitgate-trip, 2079 'combat hold', 604 no-state-read stalls. Reading (U): the hero cycled through Catacombs Level 1 (deaths and door loops on the way down) and never got to the Andariel floor; this matches the Sorceress door-grid finding (baseline 2/10). Provisional until the SoloLeveling weights and builds rerun (coordinator note 2026-12-22). Done when: the cause of the Catacombs Level 1 loop is named (door handling, kit gate or death loop) and a fixed pin gets this seed through to an Andariel attempt.

Note 2026-12-23 (coordinator): `internal/nav/gatedoor.go` is NOT the cause (the door lines were symptoms; cause = caster life-100 floor on the underground_passage road per docs/probes/sorcdoor1-cause-2026-12-23.md). Criterion 2 needs andyhold (TASK-75518, merged) and tapcap (TASK-75520, merged) plus a decision on the floor/table, which is an OWNER decision and has not been made. Do not close this card until that decision and the rerun.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cause of the Catacombs Level 1 loop named from this log (U today)
- [ ] #2 rerun of seed 6110 on a fixed pin reaches an Andariel boss attempt
<!-- AC:END -->
