---
id: TASK-1240
title: >-
  paladinlate: prove the late Paladin example skills from a played-clone save of
  the canary hero
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T14:33:00Z'
updated_date: '2026-11-29T20:45:00Z'
labels:
  - bot
  - drill
dependencies:
  - TASK-1222
  - TASK-1235
priority: high
ordinal: 586000
card: "paladinlate"
branch: agent/paladinrerun
lane: now
ship: on
evidence: per-skill table in docs/probes/paladin-late-proof-2026-11-29.md
owns:
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/herostage_test.go"
  - "internal/scenario/herosave.go"
  - "internal/scenario/earned.go"
  - "internal/scenario/fromsavefile_test.go"
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "data/capabilities/proven.json"
  - "internal/delivery/proven_test.go"
  - "docs/probes/paladin-late-proof-2026-11-29.md"
  - "docs/probes/paladinlate/"
  - "docs/probes/paladinproof/attrib.py"
  - "docs/probes/test-characters.md"
  - "docs/process/test-heroes.md"
exclusive:
  - "instance:pg-slots"
contracts: []
result: "Rerun 2026-11-29 (agent paladinrerun, lab d2d rebase-20261130, bot with TASK-1322): hero still stays clvl 20 (cleared Catacombs/Cellars are not re-farmed, planner falls back to clvl 1-7 fields after ~90 virtual min, 15-30 XP/min), stopped at 239-275 virtual min, 0 writes after start, not judged; Blessed Hammer and Concentration still NOT proven, no rows. Earlier: Verified live: pre.from_save now loads a staged save on the lab d2d (three runner fixes: save folder, default difficulty, self-check skip; unit tests for two classes) and the played-clone set pal-canary-clvl20 (clvl 20, EARNED) plays with 0 writes. The 3-seed clone row was stopped unjudged after 825 to 887 virtual minutes (worker host too loaded to finish in its wall cap); no seed reached clvl 21 because the level plan sends a clvl 20 hero back to clvl 1-7 fields. Blessed Hammer and Concentration NOT proven, no proven.json rows. Build-specific data: the Paladin plan table and profile, none in Go."
partial: true
partial_reason: "merged on origin/main (c1a20ae35 Merge agent/paladinrerun: Merge branch 'main' into); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 Scenario loadout.paladin-example-clone runs 3 seeds from the set with ; #4 Skills GREEN in 2 of 3 zero-write runs get proven.json rows with hero "
merge_hash: "c1a20ae35"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the five late Paladin example skills could not be proven on a fresh hero (docs/probes/paladin-proof-2026-11-29.md section 4); the user approved a lab-only played-clone of the canary hero (2026-11-29). Done when: the late reachable skills have a zero-write verdict from the clone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A played-clone hero set of the canary Paladin exists in the lab corpus (outside the repo, sha256 per file) and is recorded in docs/probes/test-characters.md
- [x] #2 pre.from_save is verified to load the staged hero on the lab d2d (fixed in the runner if it did not)
- [ ] #3 Scenario loadout.paladin-example-clone runs 3 seeds from the set with zero writes after start; casts attributed per skill with attrib.py
- [ ] #4 Skills GREEN in 2 of 3 zero-write runs get proven.json rows with hero played-clone, TestProvenRowsAreEvidenced extended; unreachable skills listed, no rows
<!-- AC:END -->
