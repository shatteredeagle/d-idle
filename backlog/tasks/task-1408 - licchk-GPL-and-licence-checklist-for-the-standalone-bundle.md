---
id: TASK-1408
title: 'licchk: GPL and licence checklist for the standalone bundle'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T22:01:00Z'
updated_date: '2026-11-30T22:14:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 658000
card: "licchk"
no_milestone: "follow-up of the standalone research card"
branch: agent/licchk
lane: next
ship: on
evidence: docs only, no runtime path
result: "docs/research/standalone-licence-checklist-2026-11-30.md written; docs only, not verified live, not legal advice"
owns:
  - "docs/research/standalone-licence-checklist-2026-11-30.md"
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
- [x] #1 Checklist doc written with V/U tags
- [x] #2 Not legal advice stated; open lawyer questions listed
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
