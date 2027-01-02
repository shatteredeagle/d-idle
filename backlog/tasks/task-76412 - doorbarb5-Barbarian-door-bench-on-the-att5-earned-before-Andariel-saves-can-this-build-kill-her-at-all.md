---
id: TASK-76412
title: 'doorbarb5: Barbarian door bench on the att5 earned before-Andariel saves (can this build kill her at all)'
status: Proposed
assignee:
  - live-agent
created_date: '2027-01-02T16:10:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69610000
card: "doorbarb5"
serves: "evidence"
no_milestone: "lab experiment, coordinator 2027-01-02: separate can-it-kill from walk/supply failures (G1 att5)"
branch: agent/lab-cards-2027-01-02
lane: now
verify: live
verify_by:
  - "live-arm"
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "doorbench.sh batch on the worker host for bar-earned-before-andariel-129566 and -129567 (Barbarian) x baseline, seeds 7500-7509, then summary"
started: 2027-01-02
owns:
  - "docs/probes/doorbarb5-2027-01-02.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: G1 att5 confounds can-this-build-kill-her with walk and supply failures. Reuse the existing Barbarian template row arena.andariel.barbarian.doorbench (card doorbarb, data/doorbench/variants.json baseline) with the earned att5 snapshots (bar-earned-before-andariel-129566, -129567; Earned, lab-played, no setup write). No new knob, no new row. Run needs: owner go per arm (each doorbench batch is an arm), a free hidden worker instance, PG_D2D_BIN on the shipping pin. Done when: the summary per key exists and is sent to the coordinator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Promoted keys bar-earned-before-andariel-129566 and -129567 (att5 arms, pin eb77c9ee64) confirmed in the corpus with clvl 17-19 and lab-played provenance; clvl and kit recorded
- [ ] #2 doorbench.sh batch ran on the current shipping pin: 10 seeds per key (baseline block 7500-7509), extended to 40 seeds per key only with the owner go; summary read, void runs reported separately
- [ ] #3 Result sent to didle-coordinator: kills/runs per key, deaths, life lost, labelled Earned (zero setup writes, writes after start 0) and what it says about the build versus walk/supply
- [ ] #4 Live check: doorbench.sh batch on the worker host for bar-earned-before-andariel-129566 and -129567 (Barbarian) x baseline, seeds 7500-7509, then summary (live check)
<!-- AC:END -->
