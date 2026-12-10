---
id: TASK-1581
title: 'thrashfix: kit read at departure edge, town-thrash gap 600 s'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T23:17:00Z'
updated_date: '2026-12-07T21:39:00Z'
labels:
  - bot
  - bot-fix
milestone: m-21
dependencies: []
priority: medium
ordinal: 725000
card: "thrashfix"
branch: agent/thrashfix
lane: next
owns:
  - "docs/research/town-thrash-analysis-2026-12-03.md"
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
  - "docs/invariants.md"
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
- [x] #1 field-entry-no-kit reads the kit at the departure edge
- [x] #2 town-thrash GapSec 600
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
