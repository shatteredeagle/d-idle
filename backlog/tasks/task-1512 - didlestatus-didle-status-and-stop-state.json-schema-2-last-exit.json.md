---
id: TASK-1512
title: 'didlestatus: didle status and stop, state.json schema 2, last-exit.json'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T15:14:00Z'
labels:
  - bot
  - feature
  - lane-ship
milestone: m-24
dependencies: []
priority: medium
ordinal: 704000
card: "didlestatus"
branch: agent/didlestatus
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "didle status [--json] and didle stop (stop.request file, same ordered stop as Ctrl+C), state.json schema 2 with heartbeat, last-exit.json; verified offline only (fake runner, -race, GOOS=windows/darwin vet); not run on a real Linux or Windows desktop. Drill: (1) Linux: start didle, status=running(0), kill -9 the launcher, status=crashed(5), didle stop=4; (2) start again, didle stop from a second terminal, hero save time changes, status=4, last-exit.json says stopped by didle stop; (3) Windows 11: start didle.exe without a console (conhost --headless), didle status, didle stop, check the .d2s time changed and OpenProcess liveness after Task Manager kill. [bclean-verify2 2026-12-20] Verified live: didle status/stop, state.json schema 2, last-exit.json ran on a real Windows PC and a real Linux box (W1-W9, L1-L7 VERIFIED; kill -9 shows 'crashed ... pid gone', stop exit 0 in 5.4 s). AC5 (real Windows and Linux desktop drill) is that drill."
evidence: "docs/probes/monitoring-drill-2026-12-02.md (rows W1-W9, L1-L7)"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slice 1 of docs/research/tray-monitoring-plan-2026-12-02.md (user decision 2026-12-02: no-tray monitoring part). No tray, autostart or background mode.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle status [--json] reports stopped, starting, running, crashed, unresponsive from state.json, a pid check and last-exit.json, never the token
- [x] #2 didle stop asks the running launcher for the normal ordered stop (bot saves first) and waits
- [x] #3 state.json schema 2 (backward compatible) with heartbeat, last-exit.json on exit; docs/standalone-bundle.md updated
- [x] #4 Unit and end-to-end tests with the fake runner pass; GOOS=windows go vet clean
- [x] #5 Real Windows and Linux desktop drill (checklist in the card result)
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
