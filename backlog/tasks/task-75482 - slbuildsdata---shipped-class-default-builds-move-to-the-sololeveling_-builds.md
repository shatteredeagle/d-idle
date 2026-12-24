---
id: TASK-75482
title: "slbuildsdata: shipped class default builds move to the sololeveling_* builds"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T01:55:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69267000
card: "slbuildsdata"
branch: agent/slbuildsdata
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: "merged, not verified live: classDefault of Sorceress, Necromancer, Amazon, Assassin, Barbarian and Druid is the sololeveling_<class>_start build (Paladin untouched, D4); config_hash 685ac74c3abd -> 157ed4f0f070; weights rows added for sololeveling_druid_fury, _druid_rabies (melee) and _necromancer_bonefinal (caster), V read of BF line 7-8"
evidence: "go test -p 1 ./internal/plandata ./internal/gearscore ./internal/leveler; go test -run 'Default|Catalog|ClassDefault|Plan' ./cmd/d2bot; go run ./cmd/effcfg --app --check; merge 4f0582369d of agent/slbuildsdata on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
lane: next
verified: U
owns:
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/catalog.go"
  - "internal/plandata/catalog_test.go"
  - "internal/gearscore/weights.json"
  - "internal/gearscore/SOURCES.md"
  - "internal/leveler/sldefault_test.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sldecision (2026-12-22) says the bot emulates SoloLeveling builds for every class. The shipped classDefault entries in internal/plandata/build-catalog.json (Sorceress sorceress_leveling_vitfirst, Necromancer necromancer_summoner_normal30 and the other classes' defaults) move to the sololeveling_* builds. Do not queue before the coordinator is asked: changing a shipped default build changes the config hash (CFG chain). The 2026-12-21 D4 says the Paladin default flip waits on one earned replication on the current tip; leave Paladin out until that is read. Only after card sldecision is merged. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 classDefault of every class except Paladin names its sololeveling_* start or leveling build, tests for two classes pass
- [x] #2 Config hash change reported to the coordinator before queueing; Paladin untouched until D4 is read
<!-- AC:END -->
