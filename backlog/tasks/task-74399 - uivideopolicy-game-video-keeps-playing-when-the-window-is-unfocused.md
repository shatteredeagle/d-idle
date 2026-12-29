---
id: TASK-74399
title: 'uivideopolicy: game video keeps playing when the window is unfocused'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T21:59:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68745000
card: "uivideopolicy"
branch: agent/uivideopolicy
lane: parked
verified: offline
evidence: "merged via queue #3206 (commit 933ea19, 2026-12-13); not verified live"
result: "Video keeps playing unfocused (inactive); hidden/paused/detached or panel off screen stops; idle gate off by default (idleAfter null), fps cap unchanged. mac.sh check green (345 tests). Not verified in a live window. | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: needs a real game picture in a real window; widget tests only so far; no new video work (Freeze) | Cleanup 2026-12-20 (bclean-verify7): kept in Verify, live check still wanted: needs a real game picture in a real window; widget tests only so far; no new video work (Freeze)"
live_check: "start the Flutter app against a bot run with --watch-video (docs/ui-rc.md rows 20, 22), focus another window for 60 s; success: frames shown per second stays above 0 while unfocused and stops on minimize"
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
owns:
  - "ui/lib/state/video_model.dart"
  - "ui/lib/panels/video_panel.dart"
  - "ui/test/video_panel_test.dart"
  - "ui/test/live_view_test.dart"
  - "ui/test/live_fps_test.dart"
exclusive: []
contracts: []
board_note: "agent/uivideopolicy card merged to origin/main (933ea19f6b, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Video plays while unfocused (inactive), stops when hidden/paused/detached or panel off screen
- [x] #2 Idle gate off by default; fps cap unchanged
- [x] #3 Unit tests and mac.sh check pass
<!-- AC:END -->
