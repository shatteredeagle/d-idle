---
id: TASK-75302
title: 'sorcdoor: Sorceress door potion check equals the board gate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T18:09:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69174000
card: "sorcdoor"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/sorcdoor
lane: next
verified: offline
result: Sorceress Andariel row pullMinPotions 6 -> 1 (data, equals board gate potions 1); Paladin row unchanged at 6; two-build test in internal/boss; merged, not verified live
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: Sorceress arm with the row at 1 vs control; attempts started per arm."
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/lines_test.go"
  - "internal/boss/yield_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 -p 1 ./internal/boss ./internal/watch ./internal/plandata ./internal/task ./internal/bot ok; effcfg --app hash 63982604183e unchanged; merge ce57014e01 of agent/sorcdoor on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 8; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling has no potion gate (`!me.andariel` only, `Globals.js:255-259`). Ours is inconsistent inside itself: board gate `potions` 1 (`actgates.json:15`) but `pullMinPotions` 6 at the lair door (`internal/boss/encounters.json:121`, the row's own note says it was written when the board gate was 6; SORC E7, TOP DEVIATIONS 5). A hero that passed the board waits at the door until it has 6 (U whether the check is still enforced).

Metric: Andariel attempts started per arm and time from clvl 16 to the first attempt; deaths per attempt must not rise above the Paladin control.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): Sorceress arm with the row at 1 vs control; attempts started per arm.
<!-- AC:END -->
