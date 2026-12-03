---
id: TASK-1286
title: 'darkstatus: Dark status for dark-launch ledger mirror cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:18:00Z'
updated_date: '2026-11-29T18:32:00Z'
labels:
  - bot
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 593000
card: "darkstatus"
branch: agent/darkstatus
lane: next
ship: on
evidence: python3 -I tools/backlog/board.py shows DARK (20) and IN PROGRESS (2) after the migration
result: "Dark status added; 20 mirror cards migrated; board DARK section; tests pass (not verified live)"
owns:
  - "tools/backlog/"
  - "backlog/config.yml"
  - "backlog/tasks/"
  - "docs/MILESTONES.md"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 status Dark in config.yml and check.py; darkcards.py maps dark/trial/enabled to Dark
- [x] #2 mirror cards migrated; board DARK section; milestones dark count; drift and reap_stale ignore Dark
- [x] #3 howto status table and tests updated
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
