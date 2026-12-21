---
id: TASK-1276
title: 'dark-town.plan: dark-launch knob town.plan (ledger mirror)'
status: Dark
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
milestone: m-13
dependencies: []
priority: medium
card: "dark-town.plan"
mirror: darklaunch
knob:
  - "town.plan"
owns:
  - "data/darklaunch/town.plan.json"
exclusive: []
contracts: []
lane: next
lane_note: "backlog cleanup 2026-12-20: ledger row town.plan is enabled (code default 0, on in a sandbox or the app preset). review_by 2026-12-29; stages 4 and 5 unproven (dlapply 2026-12-08: keep dark, split per stage or pick the stage to graduate). TASK-764 (delete stage 0) waits on this card."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/town.plan.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: fabletown / ADR 0028 (1ae9e51ae). Why off: Staged 0..5; stages 1 to 3 merged (town3, town4, town5), stage 0 is the old town code and the default. Needs the invariant counts (invmon) as the before/after measure; card townflip owns the flip. Enable criteria: Stage 2 scenario set green; scenario/drill green, then flip on the sandboxes with a 24 h invariant-monitor watch and automatic revert on a hard breach; stages 3, 4, 5 the same, one at a time (no owner look; synthetic proof per stage, ADR 0028 amended 2026-11-28) Review by: 2026-12-09.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
