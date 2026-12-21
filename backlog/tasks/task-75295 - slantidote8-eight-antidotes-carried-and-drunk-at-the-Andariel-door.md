---
id: TASK-75295
title: 'slantidote8: eight antidotes carried and drunk at the Andariel door'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:08:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69168000
card: "slantidote8"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slantidote8
lane: next
verified: U
result: "merged, not verified live: Andariel rows preAntidotes 1 -> 8 and carryAntidotes 4 -> 8 (all five class rows, data only, no knob); the gate takes the stock from the row (max with the plan), so gate.go is unchanged; two-build tests (Sorceress, Paladin) drink 8 and read 8/8 (12 with a living merc, mercShare 4 on top, unchanged)"
evidence: "go test -p 1 -count=1 -short ./internal/boss ./internal/task ./internal/plandata ./internal/effcfg ./internal/combat ./internal/bot; effcfg --app hash unchanged 74cf2b26a97d"
partial: true
partial_reason: 'live reading (criterion 2) not taken'
live_check: "lane-lab: one arm group on the earned Andariel run; read poison damage share and deaths per arm."
owns:
  - "internal/boss/encounters.json"
  - "internal/task/gate.go"
  - "internal/boss/cure_test.go"
  - "internal/boss/preantidote_test.go"
  - "internal/boss/restock_test.go"
  - "internal/bot/hellrules_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 4; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling buys 8 antidotes and drinks them all whenever poison resist is under the cap, which is always in Normal (`Scripts/andariel.js:27-32`, `TownOverrides.js:726-760`; PAL B17, BARB B20). Ours: `preAntidotes` 0 or 1, `carryAntidotes` 4 (`encounters.json`, `tuning_boss.go:111`), board gate asks 2 to 3 (`actgates.json:17`). Audits differ on the split (SORC 9, PAL 2, NEC 6, AMA 8, BARB 6); this card uses 8 and 8 and lets the arm settle the split (synthesis conflict 7). Poison as a cause of death is U (Paladin kill 6140 lost 413 life at the boss, S).

Metric: poison damage share at Andariel and deaths with the poison state active, antidote gold per attempt.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): one arm group on the earned Andariel run; read poison damage share and deaths per arm.
<!-- AC:END -->
