---
id: TASK-1566
title: >-
  notiftray: notifications on by default, browser notices, Windows tray, hidden
  start
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T12:29:00Z'
updated_date: '2026-12-03T13:08:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 716000
card: "notiftray"
branch: agent/notiftray
owns:
  - "cmd/didlebundle/"
  - "internal/watch/web/"
  - "internal/watch/http_view.go"
  - "internal/watch/settingsjs_test.go"
  - "internal/watch/testdata/notifytab_test.cjs"
  - "docs/standalone-bundle.md"
result: "hero-died and needs-attention on by default in the launcher and as browser notices (notify-tab.js, Settings switches, one-time ask after an hour); vault-full dropped (no event exists), boss-ready not offered (no event); Windows tray icon through stdlib syscall (didle tray run/on/off, DIDLE_NO_TRAY, no Linux tray: needs D-Bus); Windows starts hidden after the first run from any console (--console opts out). Verified offline only (unit tests, node test, GOOS=windows build and vet); NOT verified live: the Windows checks are listed in docs/standalone-bundle.md, last section."
exclusive: []
contracts: []
lane: parked
live_check: "Windows PC: start hidden, no browser; kill the hero (or crash the launcher); success: a Windows toast or balloon for hero-died / needs-attention is shown; docs/probes/windows-hands-on-2026-12-05.md item 7."
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): Windows PC hands-on (owner hardware); reopen at the next tagged release checklist"
evidence: "git: Merge agent/notiftray (911f98d41e) on origin/main changes cmd/didlebundle/background.go, cmd/didlebundle/background_test.go, cmd/didlebundle/main.go"
verified: offline
board_note: "agent/notiftray card merged to origin/main (911f98d41e, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hero-died and needs-attention on by default (launcher and browser), vault-full dropped, switches in dashboard Settings, one-time ask after an hour
- [x] #2 Windows tray icon (stdlib syscall) with menu, opt-out documented, Linux limit stated
- [x] #3 Windows start from any console runs hidden after the first run; stop/status/open unchanged
- [x] #4 Offline tests, GOOS=windows build, real Windows checklist in docs
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
