---
id: TASK-1510
title: 'trayplan: tray and monitoring options for the stand-alone app'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T14:46:00Z'
updated_date: '2026-12-02T15:10:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 703000
card: "trayplan"
branch: agent/trayplan
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "Research and plan written (docs only, nothing run on a real desktop): no tray today; recommends status+stop+background+autostart first, optional nested-module tray companion after a user decision"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User question 2026-12-02: is there a tray or any way to monitor the stand-alone backend. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc docs/research/tray-monitoring-plan-2026-12-02.md written with current state, prior-art table, options A-D, recommendation, sliced plan and user decisions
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
