---
id: TASK-75805
title: 'baregoldproof: paired Barbarian proof of classSupply 1 + combat.noPotionHomePct 70 against both 0 (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T19:17:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69383000
card: "baregoldproof"
no_milestone: "baregold TASK-75803 proof, coordinator request 2026-12-25"
branch: agent/lab-cards-2026-12-25f
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "docs/probes/baregoldproof-2026-12-25.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator, baregold (TASK-75803, dark, hash 5b6721bcbb8f, main f1164d9450). Paired arm, one pin at or after f1164d9450 with the sidecar: treatment D2SCEN_KNOBS town.classSupply=1,combat.noPotionHomePct=70 against control both 0 (the shipped defaults), on act2v.barbarian.r1.fresh or the Barbarian Andariel row (name the row in ARM.txt). Fresh seeds registered by a worker before any run (one per arm, or more pairs with more seeds; the seed register must be present in each arm's own checkout, so the register file is overlaid from main onto the worktree and recorded in ARM.txt, per the seedsbatch finding; andyrecert.sh refuses unregistered-in-andyrecert seeds, so launch with run.sh or d2scenario -seed). Earned, writes after start 0. Signal: deaths with an empty belt (potions 0 at death) per Andariel run, plus kill yes or no and vmin. One pair is a read, not a verdict; the knob is [dark-launch], do not flip the default.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Fresh registered seeds, pin and overlay recorded in ARM.txt, Earned, writes after start 0, sidecar present
- [ ] #2 Per arm: deaths with empty belt, kill and vmin, one verdict line; no default flips
<!-- AC:END -->
