---
id: TASK-75314
title: 'necro-ab: earned A/B Necromancer SoloLeveling Start vs summoner'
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
  - TASK-75217
priority: medium
ordinal: 69186000
card: "necro-ab"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: 8 or more seeds per arm, earned label."
controls: TODO
owns:
  - "tools/provingground/scenarios/slnecroab.json"
  - "docs/probes/necro-ab-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 20; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Owner decision D3: the default stays the summoner table until this earned A/B reads. Today's only comparison is CHEATED arena: summoner 7 of 7, Maxroll caster table 0 of 6, SoloLeveling Start (Teeth then Bone Spear) 0 of 8 at clvl 18, and that arm ran our combat code (NEC 1; direction only).

Metric: Andariel kill rate, deaths per run, clvl at first attempt; 8 or more seeds per arm, `writes after start: 0`, same pin.

Owner decision D3: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): 8 or more seeds per arm, earned label.
<!-- AC:END -->
