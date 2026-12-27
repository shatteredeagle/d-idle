---
id: TASK-75968
title: 'uigoldlive: analyze clean and Linux live goldens refreshed for the v0.1.11 cut'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T15:31:00Z'
updated_date: '2026-12-27T15:33:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: high
ordinal: 69438000
card: "uigoldlive"
no_milestone: "release prep, test-only"
branch: agent/uigoldlive
lane: next
verified: U
owns:
  - "ui/test/characters_replay_test.dart"
  - "ui/test/goldens/linux/live_data.png"
  - "ui/test/goldens/linux/live_disconnected.png"
exclusive: []
contracts: []
result: "merged-ready, verified on Linux only (Flutter 3.50.3 on the worker host, nice 19): flutter analyze No issues; dart format clean; flutter test +575 ~1 all passed. Linux live_data.png and live_disconnected.png were regenerated after bossready-ui (act meter and boss line): image diff shows only that added row, the rest of the strip moves down 30 px, nothing above it changed. macOS goldens NOT regenerated (lab Mac console locked). Not verified live."
evidence: "cd ui; flutter analyze; flutter test --update-goldens test/live_golden_test.dart; flutter test -j 4; dart format --set-exit-if-changed ."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator go 2026-12-27 (release prep). Done when the three boxes are ticked and tools/prequeue.sh is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 flutter analyze is clean on ui/ (characters_replay_test.dart:89 awaited)
- [x] #2 Linux live_data.png and live_disconnected.png regenerated after bossready-ui; diff shows only the act meter and boss line
- [x] #3 flutter test is green on Linux (goldens included)
<!-- AC:END -->
