---
id: TASK-1285
title: >-
  gradwave-quests: quests.boardSM, quests.refusalPark and
  quests.resumeAfterDeaths graduate default-on, knobs deleted
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:07:00Z'
updated_date: '2026-11-29T20:09:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies:
  - TASK-1284
priority: medium
ordinal: 594000
card: "gradwave-quests"
branch: agent/gradwave-quests
lane: now
ship: on
evidence: board.sm restart/stop drills GREEN on Sorceress 3 and Paladin 11, park persist GREEN on rerun (lab 28c); 20 board.* scenarios; fake-clock refusal and resume tests (two classes); sandboxes 32-35 h at 1, no revert (docs/probes/gradwave-2026-11-29.md)
result: "Three knobs deleted (internal/env/retired_quests_*.go), ledger rows default-on. The bot builds the quest board executor with SM true always (Runner.boardLegacy and the run-time SetSM calls gone); the refusal park and the death-park pause policy are always on and go off only when data/questboard/refusal.json or resume.json fails to load. Task guards: World.BoardSM now mirrors quests.board, so the floor planner of measured runs (quests.board 0) keeps the old uncoded faults and the kit plan rule (town.plan >= 2 or the board). Tests: TestBoardExecAlwaysOnTheMachine (two classes) replaces the run-time knob test; failsafe and kitplan cases rewritten; internal/bot, task, questboard, env green. Scenario triggers dropped, setup golden regenerated (188 rows, sha only). Not build-specific. Left for a cleanup card: the internal/questboard Options.SM legacy arm and its tests (docs/questboard.md removal table). Proof synthetic; not verified live in this card."
owns:
  - "internal/env/tuning_quests.go"
  - "internal/env/tuning_quests_legacy_test.go"
  - "internal/env/retired_quests_boardSM.go"
  - "internal/env/retired_quests_refusalPark.go"
  - "internal/env/retired_quests_resumeAfterDeaths.go"
  - "internal/bot/loop.go"
  - "internal/bot/questauto.go"
  - "internal/bot/questboard.go"
  - "internal/bot/task.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/fix2_test.go"
  - "internal/bot/kitplan_test.go"
  - "internal/bot/failsafe_test.go"
  - "internal/task/world.go"
  - "internal/task/gate.go"
  - "internal/questboard/exec.go"
  - "internal/questboard/resume.go"
  - "internal/questboard/resume_test.go"
  - "internal/questboard/desk_reason.go"
  - "tools/provingground/"
  - "data/stepgrounds/steps.json"
  - "docs/questboard.md"
  - "data/darklaunch/quests.boardSM.json"
  - "data/darklaunch/quests.refusalPark.json"
  - "data/darklaunch/quests.resumeAfterDeaths.json"
  - "backlog/tasks/task-1269 - dark-quests.boardSM-ledger-mirror.md"
  - "backlog/tasks/task-1270 - dark-quests.refusalPark-ledger-mirror.md"
  - "backlog/tasks/task-1271 - dark-quests.resumeAfterDeaths-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "quests.boardSM"
  - "quests.refusalPark"
  - "quests.resumeAfterDeaths"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Stacked on agent/gradwave-combat (merge after it). Done when the knobs are gone; the questboard library legacy arm is a follow-up cleanup (docs/questboard.md removal table).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 three knobs deleted, retired files, ledger default-on, knobs.md regenerated
- [x] #2 bot always builds the executor on the run machine; refusal park and pause policy always on (off only when their table fails to load)
- [x] #3 task guards' coded faults follow quests.board, so board-0 measured runs keep the old faults
- [x] #4 scenario triggers dropped, setup golden regenerated (188 rows, sha only)
<!-- AC:END -->
