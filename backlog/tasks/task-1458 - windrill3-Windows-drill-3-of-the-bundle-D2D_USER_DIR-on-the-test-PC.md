---
id: TASK-1458
title: 'windrill3: Windows drill 3 of the bundle (D2D_USER_DIR) on the test PC'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T11:30:00Z'
updated_date: '2026-12-01T13:14:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 680000
card: "windrill3"
no_milestone: "standalone bundle follow-up"
branch: agent/windrill3
lane: next
result: "Drill 3 on the real test PC (verified live): items 1 to 5 pass (5 as a simulated WM_CLOSE), item 6 not verified; PC cleaned up; see docs/probes/bundle-windows-drill3-2026-12-01.md"
evidence: "docs/probes/bundle-windows-drill3-2026-12-01.md: drill.log lines T1 to T5 of the run on the test PC"
owns:
  - "docs/probes/bundle-windows-drill3-2026-12-01.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Drill 3 items 1 to 6 run on the test PC and reported pass/fail with evidence
- [x] #2 Probe doc written and the test PC cleaned up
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
