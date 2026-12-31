---
id: TASK-75874
title: >-
  recipeseeds: register the fresh seed block of the first recipe night
  (data/seeds/heldout.d/recipenight1.json)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T04:38:00Z'
updated_date: '2026-12-26T09:37:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69401000
card: "recipeseeds"
no_milestone: "lab cards of the first recipe night"
branch: agent/lab-cards-2026-12-26b
lane: next
verified: U
result: "merged, not verified live: data/seeds/heldout.d/recipenight1.json registers the 13 seeds (8 control, 3 treatment, 2 spare); recipecheck on night-2026-12-26-recipe3 reports 0 refusals; nothing run"
controls: "free: seed registration only; no arm run, nothing measured"
evidence: "python3 -I tools/provingground/recipecheck.py check ~/.cache/tick/night-2026-12-26-recipe3.json: ok (0 refusals), registered 1623; python3 -I data/seeds/check.py ok; go test -short ./internal/scenario ok; seeds checked unspent by git grep -w and andyrecert cache names"
owns:
  - "data/seeds/heldout.d/recipenight1.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The first recipe night needs its arm seeds registered before any run, as baregoldproof did, so a night's seeds are provably fresh and recipecheck resolves them as registered (union register 1610 -> 1623). Seeds proposed: 6801 6802 6803 6805 6807 6808 6809 6810 6814 6815 6816 6817 6818; absent from data, backlog, docs/probes (git grep -w) and the andyrecert cache names, checked 2026-12-25. Groups: C-paladin 6801-6803, C-barb 6805 6807 6808, D-barb-supply 6809 6810 6814, C-amazon 6815 6816, spares 6817 6818.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/seeds/heldout.d/recipenight1.json registers (registered_before_any_run true, key recipenight1, claim text, unproof like baregoldproof): paladin-recert level.fresh-andariel-b-recert [6801,6802,6803]; barbarian control act2v.barbarian.r1.fresh [6805,6807,6808]; barbarian treatment town.classSupply [6809,6810,6814]; amazon act2v.amazon.r1.fresh [6815,6816]; spares [6817,6818]
- [x] #2 tools/provingground/recipecheck.py check on the recipe with explicit seeds lists reports 0 refusals; python3 -I data/seeds/check.py (or the data/seeds test) passes
<!-- AC:END -->
