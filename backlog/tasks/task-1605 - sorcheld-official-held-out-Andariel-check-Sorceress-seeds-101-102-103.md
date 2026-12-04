---
id: TASK-1605
title: 'sorcheld: official held-out Andariel check, Sorceress, seeds 101/102/103'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T03:14:00Z'
labels:
  - d2d
  - probe
dependencies: []
priority: high
ordinal: 730000
card: "sorcheld"
no_milestone: "one-off held-out check"
branch: agent/sorcheld
lane: next
verify: live
result: "IN PROGRESS, no verdict: official seeds 101-103 NOT run. Kit staging verified in a lab slot (GREEN) after the T18 torso failed on strength; body armour empty conflicts with actgates torso:true (owner choice pending, see probe doc). Not verified live for the verdict."
evidence: "docs/probes/andariel-heldout-sorceress-2026-12-03.md"
verified: U
owns:
  - "docs/probes/andariel-heldout-sorceress-2026-12-03.md"
  - "docs/probes/test-characters.md"
  - "data/seeds/heldout.json"
  - "data/gearTiers/sorceress.json"
  - "data/research/geartiers-rev3/sorceress.json"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Clone clvl 21 earned and stored in the hero corpus
- [x] #2 Kit staging verified on a throwaway slot before the official seeds
- [ ] #3 Seeds 101, 102, 103 run on identical data, writes after start 0 each
- [ ] #4 Probe doc, characters register and heldout.json updated
<!-- AC:END -->
