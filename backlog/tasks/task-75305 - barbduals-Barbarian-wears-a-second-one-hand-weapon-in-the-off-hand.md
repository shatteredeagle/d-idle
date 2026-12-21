---
id: TASK-75305
title: 'barbduals: Barbarian wears a second one-hand weapon in the off-hand'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: low
ordinal: 69177000
card: "barbduals"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: earned Barbarian run; share of ticks with Double Swing usable."
owns:
  - "internal/gear/gear.go"
  - "internal/gear/score.go"
  - "internal/gear/dualwield_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 12; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling's equip map allows a weapon in both hands (BARB 2, G1); ours wears a shield because no policy equips a second one-hand weapon (`internal/gear/`). First step: read what SoloLeveling actually wields (BARB G1) before any code. Without the second weapon Double Swing and Frenzy never fire (`docs/research/decomp80-barb-dual-wield-2026-12-10.md`, S).

Metric: share of Barbarian fight ticks where `gear.SkillUsable("Double Swing")` is true; Double Swing casts per 100 kills in an offline scenario.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Any leveler wiring (`internal/leveler/**`, lane bot) is a separate bot card after this one if needed.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): earned Barbarian run; share of ticks with Double Swing usable.
<!-- AC:END -->
