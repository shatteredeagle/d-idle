---
id: TASK-1570
title: 'winsoak4: Windows soak of draft didle-v0.1.4 on the test PC'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T15:02:00Z'
updated_date: '2026-12-03T20:54:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 719000
card: "winsoak4"
no_milestone: "one-off drill record"
branch: agent/winsoak4
lane: next
result: "Verified live on the test PC (no desktop session): draft 0.1.4 Windows zip (hash and current-key signature ok) ran about 5.3 h hidden via --background, clvl 1 to 9, 0 deaths; status --json, stop and restart (hero continued), launcher kill (0 orphans, status crashed), token grep 0 hits, d2bot.log rotated at 10 MiB; tray, toast, console X, autostart across log-off and the setup page are NOT checked (listed for the user). Record: docs/probes/bundle-windows-soak-0.1.4-2026-12-03.md. No code changed."
owns:
  - "docs/probes/bundle-windows-soak-0.1.4-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 5 h soak of the draft 0.1.4 Windows zip recorded
- [x] #2 status, stop/restart, kill orphans, token grep, log rotation, memory sampled
- [x] #3 items only the user can check listed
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
