---
id: TASK-1438
title: 'windrill: stand-alone Windows bundle drill on a real Windows PC'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T04:00:00Z'
updated_date: '2026-12-01T05:38:00Z'
labels:
  - docs
  - drill
dependencies: []
priority: medium
ordinal: 670000
card: "windrill"
no_milestone: "standalone bundle drill, no milestone fits"
branch: agent/windrill
lane: next
owns:
  - "docs/probes/bundle-windows-drill-2026-12-01.md"
exclusive: []
contracts: []
result: "Verified live on a real Windows 11 PC (offline, 00:00-00:30 EST): bundle runs, d2d headless plays, loopback-only dashboard with 401 without token, d2bot restarts a killed d2d (5 s), Job Object kills children, Windows memory watchdog fires, game folder unchanged (SHA-256). FAILED: hero never saved on stop (no .d2s, Save and Exit dial refused), directory fsync Access denied. Not done: wizard, 20 min run, patch download, real LAN start. PC cleaned."
evidence: "docs/probes/bundle-windows-drill-2026-12-01.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Windows bundle had never run on Windows (docs/standalone-windows.md section 5 all U). Done when: the drill record docs/probes/bundle-windows-drill-2026-12-01.md has a pass/fail per item with evidence and the drill PC is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Bundle built (cross-compiled) and the fork Windows d2d artifact used
- [x] #2 Drill checklist run on a real Windows 11 PC, every item pass/fail with evidence
- [x] #3 Everything created on the drill PC removed, stated in the doc
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
