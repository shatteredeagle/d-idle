---
id: TASK-75293
title: 'slclassrecert-launch: the earned Andariel launcher accepts every class key'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:07:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69166000
card: "slclassrecert-launch"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: run one seed per class key through the launcher on a hidden instance and read the line `writes after start: 0`."
owns:
  - "tools/provingground/andyrecert.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 2 (launcher half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling has no recert launcher; ours refuses the Barbarian key (BARB audit G8, `tools/provingground/andyrecert.py`; DRU 3 and NEC 5 name the same script). Rows for Assassin, Amazon, Druid, Necromancer do not exist, so nothing is measurable (synthesis theme T10).

Metric: each of the five class keys starts one seed through the launcher and reaches `boss_killed` or a fail line with `writes after start: 0`.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): run one seed per class key through the launcher on a hidden instance and read the line `writes after start: 0`.
<!-- AC:END -->
