---
id: TASK-1676
title: 'dlcheck: deliveryUpkeep buffs-stay-up scenario on the Mac lab'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T20:30:00Z'
labels:
  - docs
  - probe
milestone: m-13
dependencies: []
priority: medium
ordinal: 738000
card: "dlcheck"
branch: agent/dlcheck
lane: next
evidence: docs/probes/delivery-upkeep-scenario-2026-12-04.md
verify: live
verified: "live on the Mac lab (M1 mini, lockstep accelerated lab engine, CHEATED setup, writes after start 0 in 20 of 20 runs); no real game"
controls: "engine: lab line d7e6d7769 macOS CI build on the M1; bot tree agent/dlgrad1 8091dab4a plus agent/maclab; seeds 310-314 exploratory registered before the run; arms differ only in trigger.knobs combat.deliveryUpkeep 0 or 2; hero profile played clvl 30 identical setup rows; free: wall clock (accelerated lockstep)"
owns:
  - "docs/probes/delivery-upkeep-scenario-2026-12-04.md"
result: "NOT MET: Sorceress GREEN 5 of 5 at knob 2 and at knob 0 (Frozen Armor 5 casts per 12 min, uptime 0.91 fighting window, 0 deaths); Paladin RED 5 of 5 in both arms, row-for-row identical, because the hammerdin build casts no buff (0 combat buff lines, Holy Shield never cast). No regression of mode 2 against the old pass; the Paladin row is a build/scenario gap. Verified on the Mac lab, not live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner hold on graduating combat.deliveryUpkeep until the buffs-stay-up scenario passes. Done when: both arms run for Paladin and Sorceress and the evidence doc names the verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scenario run for Paladin and Sorceress, both arms, seeds 310-314
- [x] #2 Evidence doc committed
<!-- AC:END -->
