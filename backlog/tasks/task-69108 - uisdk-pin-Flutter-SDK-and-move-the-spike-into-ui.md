---
id: TASK-69108
title: 'uisdk: pin Flutter SDK and move the spike into ui/'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: high
ordinal: 68703000
card: "uisdk"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uisdk
lane: next
verified: U
owns:
  - "ui/"
  - "docs/ui-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 1 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md. Say in the result how the Mac build is driven (tools/labmac.sh has the kinds run, bossarena, staged today; a ui kind may be needed in the ops repo, report it, do not edit the ops repo from here). ui/ stays outside the Go module (no .go files inside). Done when the criteria hold on the lab Mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 df -h on the lab Mac printed before the SDK install (the Mac disk was 97 to 98 percent full, flutter-decision-pack risk 8); one shared SDK path; ui/.flutter-version equals 'flutter --version' on the Mac
- [ ] #2 ui/ created from experiments/flutter-mac (pubspec.lock committed); 'cd ui && flutter pub get --enforce-lockfile && flutter analyze && dart format --set-exit-if-changed . && flutter test' exit 0 on the lab Mac
- [ ] #3 'flutter build macos --release' exits 0 on the lab Mac; design tokens (colours, spacing, radii, type, motion durations) live in a data file loaded at start, not Dart constants
- [ ] #4 the three bake-off reference pictures (docs/research/data/bake-flutter/bake-flutter-{live,vault,quests}.png) regenerate from the scaffold's golden tests and the run is repeated twice with identical sha256
<!-- AC:END -->
