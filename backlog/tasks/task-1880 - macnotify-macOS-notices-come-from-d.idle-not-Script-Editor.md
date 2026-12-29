---
id: TASK-1880
title: 'macnotify: macOS notices come from d.idle, not Script Editor'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T17:00:00Z'
updated_date: '2026-12-05T17:50:00Z'
labels:
  - ops
  - chore
  - unverified-live
  - lane-ship
dependencies: []
priority: high
ordinal: 735000
card: "macnotify"
no_milestone: "follows macrelease line"
branch: agent/macnotify
lane: parked
verified: offline
live_check: "Mac mini with an unlocked screen and notification permission granted; run `didle notify test`; success: a banner titled with the d.idle name and icon appears (usernoted log shows app.didle.app, not com.apple.ScriptEditor2) and clicking it runs didle open"
owns:
  - "cmd/didlebundle/notice_spool.go"
  - "cmd/didlebundle/notice_spool_test.go"
  - "cmd/didlebundle/notify.go"
  - "cmd/didlebundle/notifycmd.go"
  - "cmd/didlebundle/tray_darwin.go"
  - "cmd/didlebundle/main.go"
  - "release/macos/menubar/main.swift"
  - "docs/research/mac-notifications-2026-12-05.md"
  - "docs/probes/mac-notify-2026-12-05.md"
  - "docs/standalone-bundle.md"
  - "docs/process/leakcheck-allow.txt"
evidence: "go test -p 1 ./cmd/didlebundle ./cmd/didleapp ./internal/gclock ok; GOOS=windows/linux vet ok; Mac: signed unnotarized app built, helper compiled, notice spooled and picked up, permission request sent as app.didle.app (usernoted log); the permission prompt is blocked while the Mac screen is locked, so the banner and the click are not seen"
result: "On macOS, didle writes each notice as a small file in <data>/notices/ and the menu bar helper (inside d.idle.app) posts it with UNUserNotificationCenter, so it carries d.idle's name and icon and a click runs didle open. osascript stays only as the fallback (no helper known, tray off). Offline tests cover helper chosen, fallback chosen, text never in a script, file mode 0600, pruning. Verified on the Mac: build and signing, spool pickup, the request is made as app.didle.app (the old path shows as com.apple.ScriptEditor2 in the same log). NOT verified: the permission prompt, the banner and the click (screen locked); the owner clicks once, see the probe. Cleanup 2026-12-20: stays Verify: the 2026-12-05 probe could not show the permission prompt (screen locked), so the banner itself is U."
exclusive: []
controls: "no game run, no hero; Mac session with a scratch support and data folder, signed unnotarized app, owner notification settings untouched; writes after start: none; the live banner and click are not seen (screen locked)"
contracts: []
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): Mac mini notification check; reopen at the next tagged release checklist"
board_note: "agent/macnotify card merged to origin/main (d148c3b904, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a click on a d.idle alert on macOS opened Script Editor, because osascript notices belong to it. Done when: notices are posted by d.idle itself.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 helper posts spooled notices; Go prefers the helper and falls back to osascript with text as argv
- [x] #2 offline tests for both paths, spool content, mode 0600, pruning
- [ ] #3 live: permission prompt answered, banner shows d.idle, click opens the dashboard (owner, one click)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
