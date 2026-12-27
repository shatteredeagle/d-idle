---
id: TASK-75969
title: 'uipubver: ui/pubspec.yaml version 0.1.11+1 so the About line says 0.1.11'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T15:47:00Z'
updated_date: '2026-12-27T15:48:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: high
ordinal: 69439000
card: "uipubver"
no_milestone: "release prep"
branch: agent/uipubver
lane: next
verified: U
owns:
  - "ui/pubspec.yaml"
exclusive: []
contracts: []
result: "ui/pubspec.yaml version 0.1.8+1 -> 0.1.11+1; pubspec.lock unchanged; flutter pub get --enforce-lockfile ok. flutter analyze shows only the known characters_replay_test.dart:89 warning, which agent/uigoldlive (#4466) fixes; nothing new from this change. Not verified live: the About line in a built Mac window is checked when the release app is built."
evidence: "cd ui; flutter pub get --enforce-lockfile; flutter analyze; git diff --stat (ui/pubspec.yaml only)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator, release prep 2026-12-27: tools/macsign.sh --stamp-ui reads the About version from pubspec.yaml; the 0.1.10 Mac window said 0.1.8. The workflow --version change is a protected file and is the owner's.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/pubspec.yaml version is 0.1.11+1 and pubspec.lock is unchanged
- [x] #2 flutter pub get --enforce-lockfile and flutter analyze stay clean
<!-- AC:END -->
