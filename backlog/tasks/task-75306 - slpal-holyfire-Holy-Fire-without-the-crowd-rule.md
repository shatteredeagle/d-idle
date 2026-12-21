---
id: TASK-75306
title: 'slpal-holyfire: Holy Fire without the crowd rule'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75300
priority: low
ordinal: 69178000
card: "slpal-holyfire"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm on the Paladin default; killtime and XP per minute."
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 14; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling uses its aura attack as the main band; ours casts Holy Fire only against 3 or more hostiles (`needsCrowd` in the Zeal band, PAL 5, `profiles.json`) and the fresh default has no Holy Fire until clvl 10 (PAL A2). Drop `needsCrowd` or lower the minimum.

Metric: Andariel and Blood Raven `killtime` line; XP per minute clvl 8 to 17, same pin and seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): paired arm on the Paladin default; killtime and XP per minute.
<!-- AC:END -->
