---
id: TASK-1401
title: 'oqsafety: open questions on surviving and routing Normal clvl 1 to 30'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T19:11:00Z'
updated_date: '2026-11-30T19:22:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 655000
card: "oqsafety"
no_milestone: "docs-only research doc"
branch: agent/oq-safety
lane: next
result: "docs-only research doc; sources read as tagged; nothing verified live"
evidence: "docs/research/open-questions-safety-2026-11-30.md"
owns:
  - "docs/research/open-questions-safety-2026-11-30.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Research doc; done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc written with tagged sources and data comparison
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
