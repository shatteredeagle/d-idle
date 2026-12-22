---
id: TASK-75256
title: 'g1pal: Paladin G1 reading, 10 fresh earned seeds on the current tip'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T02:07:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies:
  - TASK-75255
priority: high
ordinal: 69136000
card: "g1pal"
no_milestone: "gate reading for the G1 rule card g1rule"
branch: agent/lab-cards-2026-12-22
lane: next
verified: U
partial: true
partial_reason: "card filed by the coordinator; the run happens later in lane-lab"
evidence: "runs: arms SXP6120 to SXP6145 via the lab launcher (tools/provingground/andyrecert.sh run level.fresh-andariel-b-recert Paladin <seed>), results.json asserts no_writes ok and boss_killed ok per seed, ledger run_label Earned writes_after_start 0; report: python3 -I tools/provingground/andyrecert.py report"
result: "10 of 10 fresh Paladin seeds killed Andariel earned on one pin (origin/main cf5d8010d9, stallroot3 included, no knobs, row level.fresh-andariel-b-recert, engine e882f88b): kills 10 of 10 (gate 8 of 10; 0.1.9 reading was 5 of 10), all GREEN, label Earned, writes after start 0, no VOID. Virtual minutes seed 6120 202, 6121 218, 6122 211, 6123 282, 6140 192, 6141 169, 6142 178, 6143 179, 6144 245, 6145 166 (median 198, wall 10-17 min each). Arm effcfg hash and results config_hash 4eb96e13de5b on all ten; release/gates.json config_hash reads 39f8bed6fe65 (difference not explained here). Seeds registered in data/seeds/heldout.d/andyrecert.json spare_seeds before the run. Verified live on the worker host. The probe doc table (AC 2) is still to be written by a worker from the run dirs."
controls: TODO
owns:
  - "docs/probes/g1-paladin-current-tip-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved 2026-12-20 the G1 rule (current engine, one attempt per code version). Run after the Sorceress experiment (max 4 concurrent arm slots, freeze lifted by the coordinator). Seeds from the reserved range, registered before the start. Done when: the table and verdict are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 10 fresh Paladin seeds run earned (writes after start 0) on one pinned current tip, one attempt each
- [ ] #2 kills per seeds table in the probe doc with config hash and tip; read against 5 of 10 (0.1.9) and 8 of 10
<!-- AC:END -->
