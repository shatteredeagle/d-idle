---
id: TASK-75316
title: 'slstat-arms: SoloLeveling stat order as a paired arm per class'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:12:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75309
priority: low
ordinal: 69188000
card: "slstat-arms"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm per class."
controls: TODO
owns:
  - "tools/provingground/scenarios/slstat.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 22; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Druid: SoloLeveling no energy, ours +45 vitality (DRU 1); Barbarian: Strength to 61 by clvl 17 vs Vitality first (BARB 9); Assassin and Amazon: Str/Dex or vitality stop (ASS 8, AMA 5). All numbers are CHEATED or computed; the audits say arm first, do not change the table. The tables are already in the repo (`sololeveling_<class>_start`).

Metric: life at clvl 12, 17, 18 and deaths, same seeds, SoloLeveling stats vs our default.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): paired arm per class.
<!-- AC:END -->
