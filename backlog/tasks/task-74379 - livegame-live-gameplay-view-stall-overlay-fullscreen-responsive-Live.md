---
id: TASK-74379
title: 'livegame: live gameplay view (stall, overlay, fullscreen, responsive Live)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T18:53:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68740000
card: "livegame"
branch: agent/uilive
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
verified: offline
result: "Live view: stall/reconnect, overlay, fit, fullscreen (needs a Navigator above Shell), responsive Live, native-rate cap 30 (nativeFps 25). Offline tests only (flutter test, fake frames + loopback bench 30 fps end to end); not verified against a live bot."
evidence: "merged to main, merge commit a25bbf7e4 (board-close sweep 2026-12-17: status from the card and git, no new run)"
live_check: "run the d.idle app against a real bot with -watch-video: success = live view shows frames at about 25 fps, stall overlay on a paused stream, fullscreen works"
owns:
  - "ui/lib/panels/video_panel.dart"
  - "ui/lib/state/video_model.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/live_view/"
  - "ui/test/video_panel_test.dart"
  - "ui/test/live_view_test.dart"
  - "ui/test/live_fps_test.dart"
exclusive: []
contracts: []
board_note: "agent/uilive card merged to origin/main (eba2c75424, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Video model detects a stalled stream and reconnects with clear states
- [x] #2 Video panel has hero/area/activity overlay, fit toggle and fullscreen
- [x] #3 Live section composes video, feed, hero and quest strip at desktop and narrow widths
- [x] #4 Widget tests with fake frames pass
- [ ] #5 Live check: run against a real bot with -watch-video (not run)
<!-- AC:END -->
