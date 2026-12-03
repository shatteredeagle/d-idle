---
id: TASK-1550
title: 'winsoak: Windows bundle 8h soak and drill on the test PC'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-03T05:24:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 711000
card: "winsoak"
no_milestone: "one-off drill record"
branch: agent/winsoak
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Record in docs/probes/bundle-windows-soak-2026-12-03.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 8 hour soak of the published 0.1.3 Windows zip recorded
- [ ] #2 autostart, status, stop, reused pid, open, no-redist items checked or noted
- [ ] #3 0.1.3 self-update path checked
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
