---
id: TASK-76260
title: 'corpsebody: runner step that leaves a real body in the field'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T23:26:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69552000
card: "corpsebody"
serves: "evidence"
no_milestone: "lab runner step, no milestone"
branch: agent/corpsebody
lane: next
verify: live
verified: U
result: "merged-not-verified-live: pre.body (cmd/d2scenario/body.go killAtBody, internal/scenario/bodydeath.go) kills the hero in the field with worn gear via debug die, respawns with Escape, writes the purse after the respawn and seeds deaths.json from debug corpses; corpse.stonyfield.death-retrieve uses it (spawn, life_pct and the character-died assert dropped, retrieval asserts and supplies unchanged); owns widened to corpse.json and setup-played.tsv; fake-backend tests with Sorceress and Paladin; the live run (AC2 lethal die, AC4) is lane-lab"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "corpse.stonyfield.death-retrieve ends GREEN with a true equip delta on Sorceress 12 and Paladin 11 (run.sh -id ROW -class C -seed S -parallel 1)"
started: 2026-12-31
owns:
  - "cmd/d2scenario/run.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/corpseseed.go"
  - "internal/scenario/bodydeath.go"
  - "internal/scenario/bodydeath_test.go"
  - "cmd/d2scenario/body.go"
  - "cmd/d2scenario/body_test.go"
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From TASK-76213 round 3. pre.corpse writes only deaths.json (internal/scenario/corpseseed.go: the game holds no body), so it cannot alone give a retrievable body. Needed: a runner step in cmd/d2scenario/run.go prepHero (after applySetup and the gives, before the corpse seed near line 686) that sends a lethal debug hit at the chosen cell in the field, waits for the respawn, reads the body position, then applies the supplies and seeds deaths.json from that position. Missing today: no schema field (life_pct only lowers a living hero, above 0), no runner step, lethal debug hit never run. Owning lane is lab (check.py --lane-of cmd/d2scenario/run.go); lane-bot may not edit it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre.body (name free): setup kills the hero in the declared area at a declared cell with worn gear, lets the game respawn it in town and writes the matching pre.corpse record from the real body position
- [ ] #2 the fork's lethal debug hit is run live once (docs/forkcheats.md says: not run, a hit that kills); setup-ledger purse and potion selfchecks tolerate the death (gold is lost on death: gives come after the respawn)
- [x] #3 corpse.json death-retrieve row switches from play-death to this step, retrieval assert unchanged
- [ ] #4 Live check: corpse.stonyfield.death-retrieve ends GREEN with a true equip delta on Sorceress 12 and Paladin 11 (run.sh -id ROW -class C -seed S -parallel 1) (live check)
<!-- AC:END -->
