---
id: TASK-75943
title: 'arenarow: arena preset for the door bench (fast heroes, pk4, caps, load and sha in RUN.txt)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T00:52:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69425000
card: "arenarow"
no_milestone: "lab trust"
branch: agent/lab-cards-2026-12-26i
lane: next
verified: U
partial: true
partial_reason: "card only, work not started"
result: "not started: card only"
owns:
  - "tools/provingground/doorbench.sh"
  - "tools/provingground/doorbench.py"
  - "tools/provingground/doorbench_test.sh"
  - "tools/provingground/scenarios/doorbench.json"
  - "data/doorbench/variants.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Design card 3. Fast-hero control keys replace sorc-earned-before-andariel-2730 as default control (design card 14). Same file variants.json as sabvars: one integrator, sabvars first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doorbench.sh plan --preset arena prints the interleaved job list: keys sxm3010 sxn3010 sxo3010, variant pk4 plus rung neighbours, blocks baseline+slot2, budget 40 virtual minutes, no-engage cap 12
- [ ] #2 RUN.txt records load at start, bot sha256, d2d sha256; prebuilt door-apply by default; rule file hash required before the first run
<!-- AC:END -->
