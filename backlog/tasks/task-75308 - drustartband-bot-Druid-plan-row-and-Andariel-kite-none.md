---
id: TASK-75308
title: 'drustartband-bot: Druid plan row and Andariel kite none'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:11:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75307
priority: low
size: S
ordinal: 69180000
card: "drustartband-bot"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: earned Druid run after slclassrecert-data."
owns:
  - "internal/plandata/build-sololeveling_druid_start.json"
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 15 (bot half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Druid has no kite at Andariel (DRU 3, 5); ours kites below 60 percent life. Plan row follows the hero bands of drustartband-hero (Molten Boulder first). Starting values for the encounters row come from the Sorceress row (U).

Metric: Andariel arena attempts per kill and deaths per attempt (CHEATED arena, direction only until an earned Druid run exists).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Files: `internal/boss/encounters.json`, `internal/plandata/build-sololeveling_druid_start.json`. The Andariel kite is in the encounter row, not in Go.

Done when: tests pass and `go vet ./internal/boss ./internal/plandata` is clean; the earned Druid run (after slclassrecert-data) stays open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/boss ./internal/plandata` passes: `internal/boss/encounters.json` has an Andariel row for the Druid with the kite set to none (copy the Sorceress row as a start, U) and a test asserts the Druid row has no life-percent kite while the Sorceress row is unchanged.
- [ ] #2 `internal/plandata/build-sololeveling_druid_start.json` skill rows put Molten Boulder first per drustartband-hero (same order as TASK-75307's bands); the existing plandata tests (`skillpoints_test.go`) pass.
- [ ] #3 Live check (lane-lab): earned Druid run after slclassrecert-data.
<!-- AC:END -->
