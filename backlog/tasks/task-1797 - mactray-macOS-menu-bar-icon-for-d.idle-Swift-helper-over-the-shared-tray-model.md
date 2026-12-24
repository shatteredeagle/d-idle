---
id: TASK-1797
title: >-
  mactray: macOS menu bar icon for d.idle (Swift helper over the shared tray
  model)
status: Done
assignee:
  - live-agent
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T14:17:00Z'
labels:
  - ops
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 755000
card: "mactray"
no_milestone: "follows macapp and linuxtray"
branch: agent/mactray
lane: next
verified: live
owns:
  - "cmd/didleapp/main.go"
  - "cmd/didleapp/menubar.go"
  - "cmd/didleapp/menubar_test.go"
  - "cmd/didlebundle/tray_darwin.go"
  - "cmd/didlebundle/tray_other.go"
  - "cmd/didlebundle/tray.go"
  - "cmd/didlebundle/tray_linux_test.go"
  - "cmd/didlebundle/tray_test.go"
  - "release/macos/menubar/main.swift"
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - ".github/workflows/didle-release.yml"
  - "docs/research/mac-menubar-2026-12-05.md"
  - "docs/probes/mac-menubar-2026-12-05.md"
evidence: "go test -p 1 ./cmd/didlebundle ./cmd/didleapp; tools/macapp_test.sh; on the Mac (Developer ID signed, not notarized app): status item window frame visible at the top of the screen, Stop and Start through the helper's click path, quit icon leaves d.idle running, single instance, tray off/on"
result: "release/macos/menubar/main.swift (AppKit NSStatusItem, no packages) renders `didle tray model --json` (docs/tray-model.md, card linuxtray) every 3 s and runs the row actions; menu: status, Start, Stop, Open the dashboard, logs folder, Start at login (check), Quit tray icon (d.idle keeps running). Started by the app launcher on a double-click and by the working copy's didle (login start); flock single instance; opt-out via didle tray off and DIDLE_NO_TRAY. tools/macapp.sh compiles (swiftc) and signs it inside-out (hardened runtime); CI mac-sign step compiles it (job still off). Verified live on the M4 with a Developer ID signed app: item exists on screen (window frame), Start/Stop work against the real d2d, quit leaves d.idle running. NOT verified: a real mouse click and the pixel look (no screen capture or Accessibility permission), notarization (owner step), login start, the CI job."
controls: "free: the icon starts and stops the launcher only through didle's own commands; no gameplay control"
exclusive: []
contracts: []
partial: true
partial_reason: "closed Done with acceptance box(es) #5 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request 2026-12-05: the Mac needs a tray icon to stop and start the process. Design: docs/research/mac-menubar-2026-12-05.md; probe: docs/probes/mac-menubar-2026-12-05.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Swift helper renders the shared tray model and runs its actions
- [x] #2 Launcher and didle start it; single instance; opt-out
- [x] #3 macapp.sh and the mac-sign step compile and sign it (dry-run test, YAML, bash -n)
- [x] #4 Live on the Mac: item exists, Start and Stop work, quit leaves d.idle running
- [ ] #5 Owner notarizes with notarize-app2.sh and checks the icon by eye
<!-- AC:END -->
