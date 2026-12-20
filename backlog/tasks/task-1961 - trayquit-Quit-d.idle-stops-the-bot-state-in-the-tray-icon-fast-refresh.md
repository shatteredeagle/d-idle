---
id: TASK-1961
title: 'trayquit: Quit d.idle stops the bot, state in the tray icon, fast refresh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T17:47:00Z'
labels:
  - bot
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 1808000
card: "trayquit"
no_milestone: "owner feedback on build 3"
branch: agent/trayquit
lane: next
verified: live
evidence: "go test -p 1 ./cmd/didlebundle ./internal/dbusmini/...; tools/macapp_test.sh; M4 GUI drill docs/probes/tray-quit-2026-12-05.md (Stop, Start, Quit through the helper click path) Cleanup 2026-12-20: verified live on the M4 Mac mini by the GUI drill in docs/probes/tray-quit-2026-12-05.md (Stop, Start and Quit through the helper's click path, icon busy, Starting/Stopping text, 500 ms refresh)."
result: "Quit d.idle on every platform (the model row is stop then exit, bounded wait, the tray stays with 'Could not stop d.idle' on failure), busy icon for starting and stopping, Starting.../Stopping... at once and a 500 ms re-read until settled (30 s bound), --pending flag for the Mac helper, Swift helper updated, app category games to utilities (rocket icon suspect). Verified live on the M4 for the Mac helper (click path, no mouse, no screenshot); Windows and Linux offline only. Rocket cause NOT proven."
controls: "free: not a measuring card (a UI behaviour change)"
owns:
  - "cmd/didlebundle/tray.go"
  - "cmd/didlebundle/tray_model.go"
  - "cmd/didlebundle/tray_transition.go"
  - "cmd/didlebundle/tray_windows.go"
  - "cmd/didlebundle/tray_linux.go"
  - "cmd/didlebundle/tray_model_test.go"
  - "cmd/didlebundle/tray_test.go"
  - "cmd/didlebundle/tray_linux_test.go"
  - "internal/dbusmini/sni/icon.go"
  - "release/macos/menubar/main.swift"
  - "release/macos/Info.plist.in"
  - "tools/macapp_test.sh"
  - "docs/tray-model.md"
  - "docs/standalone-bundle.md"
  - "docs/research/mac-menubar-2026-12-05.md"
  - "docs/probes/tray-quit-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quit d.idle stops the bot then the tray leaves, all platforms (model, tests)
- [x] #2 State in the icon and 500 ms refresh until settled (tests with a fake clock)
- [x] #3 Live on the M4: Stop, Start, Quit through the helper
<!-- AC:END -->
