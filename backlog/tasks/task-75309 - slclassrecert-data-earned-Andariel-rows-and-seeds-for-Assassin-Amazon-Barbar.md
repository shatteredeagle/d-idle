---
id: TASK-75309
title: 'slclassrecert-data: earned Andariel rows and seeds for Assassin, Amazon, Barbar'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75294
  - TASK-75295
  - TASK-75293
priority: high
ordinal: 69181000
card: "slclassrecert-data"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one seed per class row, label Earned, `writes after start: 0`."
controls: TODO
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/andyrecert.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 2 (data half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Only Paladin and Sorceress have `-b-recert` rows (earned kills 6140, 6141, 6199). Assassin has no row (ASS 1), Barbarian is refused by the launcher (BARB 8), Druid has no row or seeds (DRU 3), Amazon no earned run, Necromancer rows `-b`/`-c` are registered but never run (NEC h, NEC 5). Without these no card of this batch is measurable (synthesis theme T10, conflict 9).

Metric: each row runs one seed to a `boss_killed` or a fail with `writes after start: 0`; 10 seeds plus spares registered before any run.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): one seed per class row, label Earned, `writes after start: 0`.
<!-- AC:END -->
