---
id: TASK-75307
title: 'drustartband-hero: Druid SoloLeveling attack bands'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75304
priority: low
ordinal: 69179000
card: "drustartband-hero"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one arm group, kill time per pack."
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 15 (hero half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Druid: Molten Boulder primary clvl 6 to 12, Eruption from 13 (DRU 8, `sololeveling_druid_start`); ours Firestorm first (`fire_sl` profile, `profiles.json`). Change the `fire_sl` bands only.

Metric: kill time per pack and mana per kill, offline two-build band test; Andariel arena attempts per kill (CHEATED, direction only).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): one arm group, kill time per pack.
<!-- AC:END -->
