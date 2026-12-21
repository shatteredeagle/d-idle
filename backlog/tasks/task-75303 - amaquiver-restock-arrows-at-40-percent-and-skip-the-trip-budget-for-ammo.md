---
id: TASK-75303
title: 'amaquiver: restock arrows at 40 percent and skip the trip budget for ammo'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69175000
card: "amaquiver"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: earned Amazon run (card slclassrecert-data) with the ammo reason in the journal; quiver-empty events 0."
owns:
  - "internal/gear/ammo.go"
  - "internal/gear/gear_test.go"
  - "internal/town/chores.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 9; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling restocks when no quiver is equipped or the quiver holds at most 40 percent (`TownOverrides.js:1299-1351`, 40 is `RepairPercent`, `Config.js:328`), checked before every attack call, not gold-gated (AMA C13, D2). Ours: reason `ammo` at 20 percent of a full stack and gold-gated (`internal/gear/ammo.go:Restock`, `internal/town/chores.go:129-131`); 6 of 24 CHEATED arena Amazon runs ended without a quiver (S, `docs/probes/amazon-andariel-2026-12-06.md`; direction only).

Metric: runs ending without a quiver (6 of 24 CHEATED arena to 0, direction only); an offline two-launcher test (bow Amazon plus one other launcher class).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): earned Amazon run (card slclassrecert-data) with the ammo reason in the journal; quiver-empty events 0.
<!-- AC:END -->
