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
branch: agent/baregoldseeds
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "seeds registered, nothing run: 6687 ctrl + 6688 treat (pair A), 6689 ctrl + 6690 treat (pair B), row act2v.barbarian.r1.fresh; offline only, not verified live"
evidence: "python3 -I data/seeds/check.py ok; seeds absent from all registers, git grep -w, git log --all -G, andyrecert/tick cache names and every worktree data/backlog/docs/probes names"
verified: U
controls: TODO
owns:
  - "docs/probes/baregoldproof-2026-12-25.md"
  - "data/seeds/heldout.d/baregoldproof.json"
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
