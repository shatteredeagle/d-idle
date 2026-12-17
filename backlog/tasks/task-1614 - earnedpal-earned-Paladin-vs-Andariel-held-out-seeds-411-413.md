---
id: TASK-1614
title: 'earnedpal: earned Paladin vs Andariel, held-out seeds 411-413'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T12:57:00Z'
updated_date: '2026-12-04T18:01:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 732000
card: "earnedpal"
no_milestone: "one-off held-out check"
branch: agent/earnedpal
lane: next
evidence: bot log lines boss run killed=true and split id=andariel per seed 411-413
verify: live
verified: offline
owns:
  - "docs/probes/earned-paladin-andariel-2-2026-12-04.md"
  - "data/seeds/heldout.json"
  - "docs/probes/test-characters.md"
result: "INFORMATIONAL, stopped by the owner after about 5 h wall, not a gate. Seeds 411-413 (fresh uncheated Paladin, writes after start 0, lab runs not a driven instance): Andariel not reached on any seed, no kill, leveler never entered Catacombs 4; clvl 20/19/17 at game minute 1188/1127/759, deaths 1/0/1; Den and Blood Raven done, Cain scroll chunk never started; act gate held on gate_torso (and earlier gate_potions). docs/probes/earned-paladin-andariel-2-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seeds 411-413 registered in data/seeds/heldout.json before any run
- [x] #2 three fresh uncheated Paladin runs reported per seed
- [x] #3 probe doc and test-characters rows written
<!-- AC:END -->
