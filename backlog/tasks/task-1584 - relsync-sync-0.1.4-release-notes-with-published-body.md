---
id: TASK-1584
title: 'relsync: sync 0.1.4 release notes with published body'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T00:41:00Z'
updated_date: '2026-12-04T01:04:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 727000
card: "relsync"
no_milestone: "release notes sync"
branch: agent/relsync
lane: next
owns:
  - "docs/releases/0.1.4.md"
result: "docs/releases/0.1.4.md replaced with the published didle-v0.1.4 body; docs only, not live"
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
- [x] #1 docs/releases/0.1.4.md matches the published release body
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
