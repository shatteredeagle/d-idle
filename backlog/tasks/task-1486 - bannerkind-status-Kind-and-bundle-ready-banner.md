---
id: TASK-1486
title: 'bannerkind: status Kind and bundle ready-banner'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T05:25:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 695000
card: "bannerkind"
branch: agent/bannerkind
lane: next
owns:
  - "internal/selfupdate/"
  - "internal/didleupdate/adapter.go"
  - "internal/didleupdate/adapter_test.go"
  - "internal/watch/web/update.js"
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
- [x] #1 Status.Kind (container|bundle), bundle banner without Install button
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
