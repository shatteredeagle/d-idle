---
id: TASK-1147
title: 'autoallocfix: autoalloc scenarios budget and Might arithmetic'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T14:19:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - ops
  - drill
milestone: m-14
dependencies: []
priority: low
ordinal: 542000
card: "autoallocfix"
lane: next
owns:
  - "tools/provingground/scenarios/autoalloc.json"
  - "docs/probes/autoalloc-lab-2026-11-28.md"
exclusive: []
contracts: []
result: "Verified on the lab (hidden slots, CHEATED banked setups, mechanics only): all five points.autoalloc-* scenarios GREEN as shipped (follows-build 60 vmin Might 7; sorc-fire goal reach:11, 150 vmin, Fire Bolt 8; refuses-locked-switch 60 vmin; necro x2 unchanged). Scenario data only, no product bug; runs cited in docs/probes/autoalloc-lab-2026-11-28.md. Nothing flipped."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Lab 2026-11-28 (docs/probes/autoalloc-lab-2026-11-28.md): the 10 virtual minute budget ends the run in about 35 s wall, before the 40 s and 50 s api triggers and before the 3 s allocator ticker has spent a Paladin's 10 points; follows-build wants Might 8 but the banked hero has no Den of Evil point. Scenario data only; a lockstep-aware ticker is a separate question.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 points.autoalloc-refuses-locked-switch is GREEN as shipped (budget in wall seconds covers the 50 s trigger)
- [x] #2 follows-build expects Might 7 (no Den quest point) and the sorc twin its own arithmetic; both GREEN on the lab
<!-- AC:END -->
