---
id: TASK-75899
title: >-
  labpool: weekly seed pool on main with allocator and spent ledger (one merge,
  manifests draw without a merge)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T14:53:00Z'
updated_date: '2026-12-26T16:36:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69408000
card: "labpool"
no_milestone: "lab redesign stage 1"
branch: agent/labpool
lane: next
verified: U
owns:
  - "data/seeds/heldout.d/labpool-2027w01.json"
  - "tools/provingground/seedpool.py"
  - "tools/provingground/seedpool_test.py"
  - "tools/provingground/recipecheck.py"
  - "tools/provingground/recipecheck_test.py"
exclusive: []
contracts: []
result: "merged offline, not verified live (no game involved): pool labpool-2027w01 (400 seeds 129300-129699, proof in unspent_proof), seedpool.py draw/status with a file-locked spent ledger, recipecheck reads pool and ledger; python3 -I tools/provingground/seedpool_test.py and recipecheck_test.py green"
evidence: "python3 -I tools/provingground/seedpool_test.py; python3 -I tools/provingground/recipecheck_test.py"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row labpool, owner Q2 yes: seeds as a weekly pool on main (one merge) plus a per-experiment manifest with claim text and arm declaration, manifest hash recorded before the first arm. The pool data file is commons: coordinator registers the seed numbers (0.6).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an experiment draws seeds from the pool with no merge; the draw is recorded in a spent ledger with the manifest hash; a double draw is refused; the label still reads registered
- [x] #2 recipecheck reads the pool and the ledger; tests cover double draw and an unregistered seed
<!-- AC:END -->
