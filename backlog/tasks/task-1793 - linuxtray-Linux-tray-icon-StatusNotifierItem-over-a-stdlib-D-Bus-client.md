---
id: TASK-1793
title: 'linuxtray: Linux tray icon (StatusNotifierItem over a stdlib D-Bus client)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-05T12:00:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 754000
card: "linuxtray"
no_milestone: "follows the standalone tray line"
branch: agent/linuxtray
lane: next
verified: offline
owns:
  - "internal/dbusmini"
  - "cmd/didlebundle/tray_linux.go"
  - "cmd/didlebundle/tray_linux_test.go"
  - "cmd/didlebundle/tray_model.go"
  - "cmd/didlebundle/tray_model_test.go"
  - "cmd/didlebundle/tray_other.go"
  - "cmd/didlebundle/tray.go"
  - "cmd/didlebundle/main.go"
  - "docs/research/linux-tray-2026-12-05.md"
  - "docs/tray-model.md"
evidence: ""
result: ""
controls: "free: a tray icon only shows and starts or stops the launcher through didle's own commands; it adds no gameplay control"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner request 2026-12-05, a tray icon to start and stop d.idle on Linux (and Mac). The module is stdlib only, so the D-Bus client is written here. Done when: the tests below pass offline and the private-bus integration test passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 stdlib D-Bus client (internal/dbusmini) with golden wire tests
- [ ] #2 StatusNotifierItem and dbusmenu on a fake bus and on a private session bus
- [ ] #3 didle tray model --json, schema in docs/tray-model.md
<!-- AC:END -->
