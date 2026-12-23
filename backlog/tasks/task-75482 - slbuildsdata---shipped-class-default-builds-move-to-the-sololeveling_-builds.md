---
id: TASK-75482
title: "slbuildsdata: shipped class default builds move to the sololeveling_* builds"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T01:55:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75490
priority: medium
ordinal: 69267000
card: "slbuildsdata"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/plandata/build-catalog.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sldecision (2026-12-22) says the bot emulates SoloLeveling builds for every class. The shipped classDefault entries in internal/plandata/build-catalog.json (Sorceress sorceress_leveling_vitfirst, Necromancer necromancer_summoner_normal30 and the other classes' defaults) move to the sololeveling_* builds. Do not queue before the coordinator is asked: changing a shipped default build changes the config hash (CFG chain). The 2026-12-21 D4 says the Paladin default flip waits on one earned replication on the current tip; leave Paladin out until that is read. Only after card sldecision is merged. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 classDefault of every class except Paladin names its sololeveling_* start or leveling build, tests for two classes pass
- [ ] #2 Config hash change reported to the coordinator before queueing; Paladin untouched until D4 is read
<!-- AC:END -->
