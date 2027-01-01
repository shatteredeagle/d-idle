---
id: TASK-74380
title: 'uirc: RC packaging for the d.idle Flutter window'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T18:54:00Z'
labels:
  - docs
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68740000
card: "uirc"
branch: agent/uirc
lane: parked
verified: offline
live_check: "on the lab Mac run ui/tools/mac.sh dmg (console unlocked): success = DMG builds and the app opens; the app and dmg steps were not run (console locked)"
owns:
  - "ui/lib/data/token.dart"
  - "ui/lib/data/connection.dart"
  - "ui/lib/main.dart"
  - "ui/tools/"
  - "ui/macos/"
  - "ui/pubspec.yaml"
  - "ui/test/rc_test.dart"
  - "docs/ui-rc.md"
exclusive: []
result: "RC checklist docs/ui-rc.md; token file fallback, adviceFor, AboutInfo, --version, mac.sh app/dmg/locked, version 0.1.8, bundle id; analyze and 259 tests pass on the lab Mac (verified); mac.sh app/dmg NOT run (console locked), shell wiring is hook-only"
evidence: "merged to main, merge commit 851f732d6 (board-close sweep 2026-12-17: status from the card and git, no new run)"
contracts: []
lane_note: "owner 2026-12-26 (popup): parked; reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC. Owner 2026-12-28 (drift triage Q20): stays parked."
board_note: "agent/uirc card merged to origin/main (1a00ac2d6e, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants a first release candidate of the native window. Done when: docs/ui-rc.md checklist exists and everything in the owned files is implemented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-rc.md RC definition of done written
- [x] #2 token file fallback, connection advice, about info, mac.sh app/dmg implemented and tested
- [ ] #3 mac.sh dmg run on the lab Mac (live check, console was locked)
<!-- AC:END -->
