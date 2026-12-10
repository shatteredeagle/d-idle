---
id: TASK-1486
title: 'bannerkind: status Kind and bundle ready-banner'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:25:00Z'
updated_date: '2026-12-02T05:51:00Z'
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
result: "selfupdate.Status.Kind (omitted for container, bundle from the didleupdate adapter); update.js hides Install and restart for bundle, copy already Ready: close didle and start it again. Not verified live; unit tests only."
evidence: "go test -p 1 internal/selfupdate internal/didleupdate internal/watch"
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: bundle banner must not offer Docker-style Install and restart. Done when: Kind set and banner depends on it.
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
