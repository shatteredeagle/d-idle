---
id: TASK-75901
title: 'expmanifest: experiment manifest schema and launcher with enforced caps, stops and start rules'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T14:54:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69410000
card: "expmanifest"
no_milestone: "lab redesign stage 1"
branch: agent/lab-cards-2026-12-26f
lane: next
verified: U
owns:
  - "tools/provingground/exp/manifest.py"
  - "tools/provingground/exp/launch.sh"
  - "tools/provingground/exp/exp_test.py"
  - "tools/provingground/recipecheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row expmanifest, owner Q2 and Q3 yes: the lab lead may write manifests and lab-directory S1 rows (never bot code, runner code, goldens or rows on main) and brief its own tooling worker. Replaces the hand-edited recipe-launch shell.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a night starts from manifests (claim text, arm declaration, pin, seeds drawn from the pool, ANDY_CAP_VMIN, stopread enforce, sentinel) with no hand-edited shell; dry run tested with fake slots
- [ ] #2 a manifest the launcher cannot enforce is refused; manifest hash recorded before the first arm
<!-- AC:END -->
