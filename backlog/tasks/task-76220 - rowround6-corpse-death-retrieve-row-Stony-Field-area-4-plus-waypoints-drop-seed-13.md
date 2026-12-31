---
id: TASK-76220
title: 'rowround6: corpse death-retrieve row, Stony Field area 4 plus waypoints, drop seed 13'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T10:10:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69546000
card: "rowround6"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/rowround6
lane: next
verified: U
result: "data fix, merged not verified live: corpse.stonyfield.death-retrieve starts in Stony Field (area 4, was Dark Wood area 5) with waypoint bits 1 and 2; seed 13 dropped (both classes BLOCKED at setup, spawn-before-hurtLast drift in cmd/d2scenario/run.go; NOTE 2026-12-31 coordinator: no Go card needed, the drift was fixed by TASK-76205 (lane-lab read on 1908707d92: seed 13 setup passes; Pal13 and Sor13 RED only because the hero never died in vmin 0..30, row design card 76213))"
partial: true
partial_reason: "data-only; death and retrieval in area 4 need a live rerun"
evidence: "go run ./cmd/d2scenario validate (453 scenarios ok); setup-golden -write regenerated setup-played.tsv"
controls: TODO
owns:
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: rerun7 showed the row put the hero in Dark Wood (Treehead boss kill, no route back). Done when: row uses Stony Field and validates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 corpse.stonyfield.death-retrieve sets area 4 (Stony Field) with waypoint bits 1 and 2
- [x] #2 seed 13 dropped from the row (spawn-before-hurtLast drift, Go fix needed)
- [x] #3 d2scenario validate and setup-golden -write clean
<!-- AC:END -->
