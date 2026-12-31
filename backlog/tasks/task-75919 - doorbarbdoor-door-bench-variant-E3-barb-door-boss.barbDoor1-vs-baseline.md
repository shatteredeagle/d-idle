---
id: TASK-75919
title: 'doorbarbdoor: door-bench variant E3 barb-door (boss.barbDoor=1 vs baseline)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T17:46:00Z'
updated_date: '2026-12-26T18:49:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69414000
card: "doorbarbdoor"
no_milestone: "lab experiment E3 (coordinator 2026-12-26)"
branch: agent/doorbarbdoor
lane: next
verified: U
result: "barb-door variant added (boss.barbDoor=1, Barbarian, baseline seeds); plan lists 10 jobs per key; offline only, not run live"
evidence: "bash tools/provingground/doorbench.sh plan --keys bar-earned-before-andariel-6807=Barbarian --variants baseline,barb-door (20 jobs); bash tools/provingground/doorbench_test.sh (all ok)"
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E3 of the Barbarian lever list: barbdoor (dark knob boss.barbDoor, merged #4409). Existing knob only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/doorbench/variants.json has variant barb-door (knob boss.barbDoor=1, class Barbarian, seed_block baseline; note: the restock visit also counts carryAntidotes 8 and pullMinPct 80, so a Barbarian with fewer than 8 antidotes or under 80 percent life also goes to town) and Apply accepts it; doorbench.sh plan lists 10 jobs per key
- [x] #2 doorbench_test.sh stays green with a test for the variant (knob merged over trigger.knobs)
<!-- AC:END -->
