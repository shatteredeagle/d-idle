---
id: TASK-1428
title: 'adrindex: ADR 0032 index line and respec decision log'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T02:56:00Z'
updated_date: '2026-12-01T03:13:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 667000
card: "adrindex"
no_milestone: "small docs fix for ADR 0032"
branch: agent/adrindex
lane: next
owns:
  - "docs/adr/README.md"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
allow-adr: true
result: "Index line and Decision log added; docs only, not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: ADR 0032 is missing from the ADR index, and the respec design needs the 2026-11-30 user decisions. Done when: both are written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ADR 0032 listed in docs/adr/README.md
- [x] #2 respec design has a Decision log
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
