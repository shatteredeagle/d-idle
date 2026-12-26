---
id: TASK-75890
title: 'paldoorarms: arms for the paldoorproof knob pair'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T08:53:00Z'
updated_date: '2026-12-26T09:37:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69405000
card: "paldoorarms"
no_milestone: "recipe night"
branch: agent/paldoorarms
lane: next
ship: on
result: "merged, not verified live: two arms for the paldoorproof pair in arms.txt; knobs3way 0 violations, recipecheck 0 refusals on a throwaway recipe; nothing run"
controls: "free: arm definitions only; no arm run, nothing measured"
evidence: "knobs3way check 15 arms 0 violations; recipecheck_test OK; recipecheck check on a throwaway paldoorproof recipe: ok (0 refusals)"
verified: U
owns:
  - "tools/provingground/arms.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The paldoorproof pair (seeds 6741-6746, data/seeds/heldout.d/paldoorproof.json) needs arm definitions so a recipe night can run control (pullMinPotions 6) and treatment (row value 1) on one pin now that the dark knob boss.pullMinPotions is on main (#4383).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/arms.txt carries arms paladin-paldoor-control (boss.pullMinPotions=6) and paladin-paldoor-treatment (row value) on level.fresh-andariel-b-palrepl; knobs3way check reports 0 violations
- [x] #2 recipecheck check on a recipe with control and dark groups using seeds 6741-6746 reports 0 refusals
<!-- AC:END -->
