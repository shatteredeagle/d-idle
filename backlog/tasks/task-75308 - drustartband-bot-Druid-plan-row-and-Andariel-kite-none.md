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
ordinal: 69180000
card: "drustartband-bot"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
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

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): earned Druid run after slclassrecert-data.
<!-- AC:END -->
