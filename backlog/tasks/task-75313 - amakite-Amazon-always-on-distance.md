---
id: TASK-75313
title: 'amakite: Amazon always-on distance'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:12:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-75309
priority: low
ordinal: 69185000
card: "amakite"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: arm on the earned Amazon recert row."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/fight.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 19; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Amazon keeps distance always: Dodge range 5 from clvl 1 and 10 from clvl 7, at any life (AMA 4, `Amazon.SoloLeveling.js`); ours kites only below 60 percent life (`internal/combat/fight.go`, `profiles.json`). Add a `kite` block to the Amazon profile (data, class row).

Metric: damage taken per kill, Andariel kills of 8 on the earned recert, deaths per 100 kills.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): arm on the earned Amazon recert row.
<!-- AC:END -->
