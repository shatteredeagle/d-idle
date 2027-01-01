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
controls: "free: the icon starts and stops the launcher only through didle's own commands; no gameplay control"
exclusive: []
contracts: []
partial: true
result: "Done as verified-live except notarization (owner decision 2026-12-28, drift triage Q8). Box #5 (owner runs notarize-app2.sh and eyeballs the icon) moves to the release checklist (no checklist file under backlog/; docs/live-checks.md row TASK-1797 #5 carries it). Earlier: release/macos/menubar/main.swift verified live on the M4, Developer ID signed, not notarized."
partial_reason: "box #5 (notarization and icon check) moves to the release checklist; owner step (owner decision 2026-12-28, drift triage Q8)"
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
