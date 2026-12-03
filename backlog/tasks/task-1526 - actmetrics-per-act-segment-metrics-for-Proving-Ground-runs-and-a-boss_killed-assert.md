---
id: TASK-1526
title: 'actmetrics: per-act segment metrics for Proving Ground runs and a boss_killed assert'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T04:03:00Z'
labels:
  - bot
  - feature
milestone: m-14
dependencies: []
priority: medium
ordinal: 708000
card: "actmetrics"
branch: agent/actmetrics
lane: next
owns:
  - "cmd/d2scenario/"
  - "internal/scenario/"
  - "docs/probes/actmetrics.md"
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
- [x] #1 d2scenario acts reads a finished run (results.json plus bot log) and prints one row per act segment
- [x] #2 boss_killed assert kind (code: boss name) evaluated from the bot log
- [x] #3 tested on the real Paladin quests run logs and a second class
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
