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
branch: agent/corpsebody2
lane: next
verify: live
verified: U
result: "merged-not-verified-live; round 2 (corpsebody2): pre.body respawn:false leaves the hero dead at the handover (runner writes debug die last, after the self-check; purse written before the death; deaths.json still seeded from debug corpses so the bot recovers it as the older gear record); corpse.stonyfield.death-retrieve uses respawn:false, retrieval asserts unchanged; round 1 respawn path kept; tests with Sorceress and Paladin; the live run (AC2, AC4) is lane-lab Live evidence 2027-01-01 (lane-lab, main f2bac435d6, startdead + corpsebody2): corpse.stonyfield.death-retrieve Sorceress 12 GREEN and Paladin 11 GREEN (Pal12 still running when written). Sor12 log: character died (seeded, x0 y0), corpse: started dead, using the older record (area 4 value 1000), corpse attempt ok=true retrieved=true equipBefore=0 equipAfter=3 ownedBefore=2 ownedAfter=5 try=1. Dirs ~/.cache/andyrecert/exp-e3-startdead-2027-01-01/. Verified live = MECHANICS ONLY: CHEATED setup (setup body death, seeded record, given items), Unverified label, never evidence for play. Pal12 GREEN too on the same run (equipBefore 0, equipAfter 4, ownedBefore 2, ownedAfter 6; mechanics only, CHEATED setup, Unverified)."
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
- [x] #2 the fork's lethal debug hit is run live once (docs/forkcheats.md says: not run, a hit that kills); setup-ledger purse and potion selfchecks tolerate the death (gold is lost on death: gives come after the respawn)
- [x] #3 corpse.json death-retrieve row switches from play-death to this step, retrieval assert unchanged
- [x] #4 Live check: corpse.stonyfield.death-retrieve ends GREEN with a true equip delta on Sorceress 12 and Paladin 11 (run.sh -id ROW -class C -seed S -parallel 1) (live check)
<!-- AC:END -->
