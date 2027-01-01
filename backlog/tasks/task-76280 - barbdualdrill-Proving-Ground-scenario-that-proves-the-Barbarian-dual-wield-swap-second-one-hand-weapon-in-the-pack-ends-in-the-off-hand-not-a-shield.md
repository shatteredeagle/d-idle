---
id: TASK-76280
title: 'barbdualdrill: Proving Ground scenario that proves the Barbarian dual-wield swap (second one-hand weapon in the pack ends in the off-hand, not a shield)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T16:42:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: high
ordinal: 69559000
card: "barbdualdrill"
serves: "evidence"
no_milestone: "lab tooling, coordinator asked for a short proof before G1 attempt 4"
branch: agent/barbdualdrill
lane: next
verified: U
result: "merged, not verified live: scenario loadout.barbarian-dualswap written, validate and setup-golden clean, never run in the game"
partial: true
partial_reason: "scenario card filed by the lab lane; a worker writes it, the boxes stay open until it runs green on main"
owns:
  - "tools/provingground/scenarios/barbdualdrill.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "backlog/tasks/task-76282*"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
No scenario exists for barbdual (docs/barbdual.md 'Live check' says not run; skpbarb wears two hax already so it cannot prove the swap). Coordinator request 2027-01-01 after barbdual2 #4796 (main b947b1c502): prove the swap live before G1 attempt 4. Setup shape: pre.worn rhand + lhand shield, pre.items second weapon where pack (see skpbarb.json, pilot-barb-gohome.json for format). Done when the scenario runs green on main and FAILs pre-barbdual2 if feasible.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scenario id loadout.barbarian-dualswap: Barbarian clvl ~10, worn one-hand weapon in rhand and a shield in lhand, a second one-hand weapon in the pack, start in town then campaign; PASS when a 'worn at zone entry' line shows slot 5 holding a weapon class (not shield class 329)
- [ ] #2 Runs under 15 virtual minutes through tools/provingground/run.sh and the Proving Ground setup golden files are regenerated
<!-- AC:END -->
