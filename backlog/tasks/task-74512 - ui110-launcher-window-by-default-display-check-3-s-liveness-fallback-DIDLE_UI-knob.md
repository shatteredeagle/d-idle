---
id: TASK-74512
title: >-
  ui110-launcher: window by default, display check, 3 s liveness fallback,
  DIDLE_UI knob
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T02:25:00Z'
updated_date: '2026-12-15T22:38:00Z'
labels:
  - bot
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 68803000
card: "ui110-launcher"
no_milestone: "rc packaging"
branch: agent/ui110b
lane: parked
verified: offline
evidence: "merged via queue #3290 (commit 2663b2b, 2026-12-15); not verified live"
live_check: "same drill as TASK-74458 plus DIDLE_UI=browser and DIDLE_UI=app; success: window by default, fallback to the browser within 3 s when the window does not come up"
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
owns:
  - "cmd/didlebundle/uiapp.go"
  - "cmd/didlebundle/uiapp_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/openwait.go"
  - "docs/standalone-quickstart.md"
exclusive: []
contracts: []
result: "Launcher opens the window by default; Linux display check, 3 s liveness fallback (fake clock), DIDLE_UI=app|browser|auto knob with DIDLE_NO_UI alias; offline tests only, not verified live. | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: real display liveness has only fake-clock tests | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: real display liveness has only fake-clock tests"
board_note: "agent/ui110b card merged to origin/main (2663b2b985, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Linux needs DISPLAY or WAYLAND_DISPLAY
- [x] #2 window exit within 3 s opens the browser
- [x] #3 DIDLE_UI=app|browser|auto knob, DIDLE_NO_UI alias
<!-- AC:END -->
