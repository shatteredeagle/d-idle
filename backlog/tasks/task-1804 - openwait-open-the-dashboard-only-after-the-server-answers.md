---
id: TASK-1804
title: 'openwait: open the dashboard only after the server answers'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T14:35:00Z'
labels:
  - ops
  - bug
dependencies: []
priority: medium
ordinal: 757000
card: "openwait"
no_milestone: "bug fix on the macrelease line"
branch: agent/openwait
lane: next
verify: live
verified: U
owns:
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/openwait_test.go"
  - "cmd/didlebundle/background.go"
  - "cmd/didlebundle/background_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/monitor.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/didlebundle/run_test.go"
  - "cmd/didlebundle/tray_model.go"
  - "docs/probes/open-wait-2026-12-05.md"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner saw a page that did not load until refreshed. Done when: every open path waits for the first HTTP answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 didle open, --open and the tray open the page only after the dashboard answers HTTP (bounded 90 s)
- [ ] #2 unit tests with a late server fail before the fix
- [ ] #3 timing checked live on the Mac
<!-- AC:END -->
