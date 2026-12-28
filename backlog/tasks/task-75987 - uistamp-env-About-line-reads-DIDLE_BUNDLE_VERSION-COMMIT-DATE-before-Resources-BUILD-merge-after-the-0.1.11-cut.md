---
id: TASK-75987
title: 'uistamp-env: About line reads DIDLE_BUNDLE_VERSION/COMMIT/DATE before Resources/BUILD (merge after the 0.1.11 cut)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T18:56:00Z'
labels:
  - ops
  - feature
  - lane-ui
dependencies: []
priority: low
ordinal: 69444000
card: "uistamp"
no_milestone: "one-package follow-up of TASK-75982 (docs/process/one-package-scope-2026-12-27.md section 6); owner approved filing 2026-12-27"
branch: agent/uistamp
lane: next
verified: U
owns:
  - "ui/lib/data/connection.dart"
  - "ui/test/rc_test.dart"
exclusive: []
result: "AboutInfo.load(executable, env) reads DIDLE_BUNDLE_VERSION/COMMIT/DATE first (empty = unset, per key over the file), then Resources/BUILD, else empty (development build); pubspec version is NOT a fallback (unreadable at runtime without a plugin and pubspec is not ours). Verified live: no; Mac run (ui/tools/mac.sh) not run, needs the lab Mac."
evidence: "flutter test test/rc_test.dart (12 pass, Linux SDK 3.50.3); flutter analyze on both files clean"
contracts: []
updated_date: '2026-12-28 00:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 6 card C. MERGE AFTER THE 0.1.11 CUT: changes the ui inputs of the 0.1.11 window (tag path). Fixes the Linux 'development build' About line with no rebuild per release. Pairs with card launchstamp.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AboutInfo.load reads the three env vars first, then Resources/BUILD, else the pubspec version; tests for env, file and none (ui/tools/mac.sh on the lab Mac only)
<!-- AC:END -->
