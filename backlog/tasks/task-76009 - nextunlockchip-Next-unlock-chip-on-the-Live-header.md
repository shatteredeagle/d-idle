---
id: TASK-76009
title: 'nextunlockchip: Next unlock chip on the Live header'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T21:01:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69451000
card: "nextunlockchip"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/nextunlockchip
lane: next
verified: U
owns:
  - "ui/lib/panels/shell.dart"
  - "ui/lib/app.dart"
  - "ui/test/goldens/linux/live_unlocks_1280.png"
  - "ui/test/goldens/linux/live_unlocks_800.png"
  - "ui/lib/panels/unlocks.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/state/unlocks_model.dart"
  - "ui/test/unlock_chip_test.dart"
  - "ui/test/goldens/linux/unlock_chip.png"
  - "ui/test/fixtures/automation_locked.json"
  - "ui/test/fixtures/automation_all_unlocked.json"
exclusive: []
contracts: []
result: "UnlockChip (unlocks.dart) + LivePanel.unlockChip slot (live.dart); chip hides with no data or nothing locked; Linux golden and tests pass; verified live: no; Mac goldens pending; app.dart wiring is the integrator patch"
evidence: "flutter test test/unlock_chip_test.dart test/uipanels_test.dart test/live_unlocks_golden_test.dart test/live_view_test.dart; flutter analyze clean"
updated_date: '2026-12-28 01:22'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A chip on the Live header: next unlock and progress (have n of m), reading GET /api/automation. unlocks.dart already shows locked rows; reuse its model. Open owner question (not blocking): locked rungs in advance versus hidden until revealed, default to what unlocks.dart shows today. Player outcome: you see what to earn next without opening Settings. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live header shows the next unlock with progress from GET /api/automation; widget test and golden; no rung literal in Dart
<!-- AC:END -->
