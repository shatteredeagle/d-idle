---
id: TASK-75317
title: 'slmerc-arm: Act 1 merc with and without the free Rogue (no default change)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:13:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75309
priority: low
ordinal: 69189000
card: "slmerc-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one paired arm."
controls: TODO
owns:
  - "tools/provingground/scenarios/slmerc.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 23; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling hires nothing before Act 2 (S, no Act 1 hire code found); ours claims the free Rogue (owner decision 2026-12-14 stands, SORC 7). One paired arm, no default change; the earned Paladin kills ran with the shipped merc policy.

Metric: gold at clvl 15, revive spend, Andariel kills, same seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): one paired arm.
<!-- AC:END -->
