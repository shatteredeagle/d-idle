---
id: TASK-75764
title: 'armdangerscore: paired knob-only arm test of combat.dangerScore (0 to 1) on the Nova Sorceress row (lab)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-24T21:37:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69371000
card: "armdangerscore"
no_milestone: "class-survival study agent/classsurvival 9b8cd9b4bd, coordinator request 2026-12-24"
branch: agent/lab-cards-2026-12-24
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing run yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "docs/probes/armdangerscore-2026-12-24.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research/class-survival-2026-12-24.md (lane-hero, agent/classsurvival 9b8cd9b4bd) section 8. Knob-only: combat.dangerScore 0 to 1 through D2SCEN_KNOBS on row level.fresh-andariel-sorc-b-recert (Nova, the arm that dies most) seeds 6110, 6111, 6115 (registered sorc-b-recert range, unspent); control = same row and seeds, knob at default; same tip and engine pin in ARM.txt of both arms. Run after the fabletrack group and the Barbarian BT arms, only when load < 30 and / > 55 GiB. Done when: three pairs read and the numbers are in the result line; any default change goes to the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paired arms on the same seeds and tip: control (knob default) and treatment (combat.dangerScore 0 to 1 via D2SCEN_KNOBS only, no code change), Earned, writes after start 0
- [ ] #2 Per pair: Andariel kill yes/no, vmin to kill, deaths per Andariel run, clvl/gold/potions/tp at the door; verdict line per the class-survival doc; no default flips (owner decision needed)
<!-- AC:END -->
