---
id: TASK-74458
title: 'uilaunch: Flutter folder bundle bin/didle-ui/ in the launcher'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T17:07:00Z'
updated_date: '2026-12-15T22:35:00Z'
labels:
  - bot
  - feature
  - lane-ship
milestone: m-19
dependencies: []
priority: medium
ordinal: 68763000
card: "uilaunch"
branch: agent/uilaunch
lane: parked
verified: offline
evidence: "merged via queue #3264 (commit 5d8ff80, 2026-12-14); not verified live"
live_check: "on a Linux desktop (DISPLAY set) extract the linux tar of a dry run and start ./didle; success: the didle-ui window opens; with DISPLAY unset the launcher prints the fallback line and serves the browser page"
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/libcheck.go"
  - "cmd/didlebundle/main.go"
exclusive: []
contracts: []
result: "Launcher finds and starts bin/didle-ui/didle-ui[.exe] in its folder on linux/windows, library hint for GTK3/libmpv, browser fallback kept. Offline tests only, not verified live. | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: real window launch from a packed bundle has not been run (docs/releases/0.1.10.md Known issues: Linux app NOT VERIFIED) | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: real window launch from a packed bundle has not been run (docs/releases/0.1.10.md Known issues: Linux app NOT VERIFIED)"
board_note: "agent/uilaunch card merged to origin/main (5d8ff80a49, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Flutter UI ships on Linux/Windows as the folder bin/didle-ui/ (owner 2026-12-14); the launcher assumed one file. Done when: both criteria hold; tests offline, not run on a real Flutter bundle (U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 uiAppPath finds bin/didle-ui/didle-ui[.exe] on linux/windows, starts it in that folder, macOS and the browser fallback unchanged
- [x] #2 GTK3/libmpv missing-package hint on Linux
<!-- AC:END -->
