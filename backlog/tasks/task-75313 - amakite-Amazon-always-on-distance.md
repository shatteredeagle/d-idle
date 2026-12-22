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
  - TASK-75306
priority: low
size: S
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

Worker notes: Files: `internal/combat/classdata/profiles.json` (Amazon row, data) and `internal/combat/fight.go` only if the kite block cannot express 'always on'. Dependencies: TASK-75309 (earned Amazon row) and TASK-75306 (profiles.json owner order: drustartband-hero 75307 -> slpal-holyfire 75306 -> amakite 75313 -> necro-dim-curse 75315).

Done when: both checks pass; the arm on the earned Amazon recert row (damage per kill, deaths per 100 kills) stays open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/combat -run 'Kite|Amazon'` passes: the Amazon profile gets a `kite` block (Dodge range 5 from clvl 1, 10 from clvl 7, at any life, internal/combat/classdata/profiles.json) and the fight loop (`internal/combat/fight.go`) keeps distance at 100 percent life for the Amazon in a fake fight; the same test for the Sorceress shows the kite stays at the 60 percent life rule.
- [ ] #2 `go vet ./internal/combat` is clean and the golden rotations test is unchanged.
- [ ] #3 Live check (lane-lab): arm on the earned Amazon recert row.
<!-- AC:END -->
