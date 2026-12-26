---
id: TASK-75878
title: 'guardnight: fire-guard arm and recipenight2 seeds (A3 one-night exception)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T04:59:00Z'
updated_date: '2026-12-26T07:39:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69402000
card: "guardnight"
no_milestone: "recipe night"
branch: agent/guardnight
lane: next
ship: on
evidence: "bash tools/provingground/knobs3way.sh check: 13 arms, 0 violations; python3 -I data/seeds/check.py ok; data/seeds/test_check.py and recipecheck_test.py ok; recipecheck on a throwaway fire vs fire-guard recipe: ok (0 refusals); seeds 6819-6826 (not 6822) unspent by git grep -w and andyrecert cache names"
result: "merged, not verified live: arm fire-guard (bot.castGuardMode=2 over fire) and 7 registered seeds (control 6819 6820 6821, treatment 6823 6824 6825, spare 6826); nothing run"
controls: "free: arm and seed registration only; no arm run, nothing measured"
verified: U
owns:
  - "tools/provingground/arms.txt"
  - "data/seeds/heldout.d/recipenight2.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner one-night exception (popup 2026-12-26) to A3: lane-lab may run ONE Sorceress pair, default vs bot.castGuardMode=2 (never block), because lane-decomp's game.exe read says a pack-click town portal has no hostile or low-life gate. No promotion to default without a new owner decision; A3 stands for every other arm.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 arms.txt carries arm fire-guard (castGuardMode=2) with a per-arm legacy=1 lift, dropped line and A3 intact
- [x] #2 recipenight2.json registers 3 control + 3 treatment + 1 spare seeds; recipecheck on a throwaway fire vs fire-guard recipe reports 0 refusals
<!-- AC:END -->
