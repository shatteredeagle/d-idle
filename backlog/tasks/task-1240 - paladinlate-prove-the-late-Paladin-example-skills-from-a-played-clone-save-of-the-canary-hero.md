---
id: TASK-1240
title: 'paladinlate: prove the late Paladin example skills from a played-clone save of the canary hero'
status: In Progress
assignee:
  - live-agent
created_date: '2026-11-29T14:33:00Z'
labels:
  - bot
  - drill
dependencies:
  - TASK-1222
  - TASK-1235
priority: medium
ordinal: 586000
card: "paladinlate"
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the five late Paladin example skills could not be proven on a fresh hero (docs/probes/paladin-proof-2026-11-29.md section 4); the user approved a lab-only played-clone of the canary hero (2026-11-29). Done when: the late reachable skills have a zero-write verdict from the clone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A played-clone hero set of the canary Paladin exists in the lab corpus (outside the repo, sha256 per file) and is recorded in docs/probes/test-characters.md
- [ ] #2 pre.from_save is verified to load the staged hero on the lab d2d (fixed in the runner if it did not)
- [ ] #3 Scenario loadout.paladin-example-clone runs 3 seeds from the set with zero writes after start; casts attributed per skill with attrib.py
- [ ] #4 Skills GREEN in 2 of 3 zero-write runs get proven.json rows with hero played-clone, TestProvenRowsAreEvidenced extended; unreachable skills listed, no rows
<!-- AC:END -->
