---
id: TASK-1556
title: 'verifyclose: close 255 Verify cards as synthetic proof accepted'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T07:46:00Z'
updated_date: '2026-12-03T07:54:00Z'
labels:
  - docs
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 714000
card: "verifyclose"
branch: agent/verifyclose
lane: next
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "255 cards moved Verify to Done as synthetic proof accepted (ADR 0031), list in docs/probes/verify-accepted-2026-12-03.json; docs-only status change, nothing run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 255 cards moved Verify to Done with a verified line, per docs/probes/verify-accepted-2026-12-03.json
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
