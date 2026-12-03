---
id: TASK-1363
title: 'groom: backlog ranking audit and stage-field proposal'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T14:00:00Z'
updated_date: '2026-11-30T14:23:00Z'
labels:
  - docs
  - research
milestone: m-10
dependencies: []
priority: medium
ordinal: 643000
card: "groom"
branch: agent/groom
result: "research doc written, docs only, nothing applied; not verified live (no game involved)"
lane: next
owns:
  - "docs/research/backlog-grooming-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the user asked whether the backlog is ordered by priority and by development stage. Done when: the doc is on main and the user decides which proposals to apply.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/backlog-grooming-2026-11-30.md covers how ranking works, the data audit and a proposed top-15 plus stage field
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
