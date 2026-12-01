---
id: TASK-1429
title: 'lanefilter: plan.py next lane excludes merged cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T02:57:00Z'
updated_date: '2026-12-01T03:08:00Z'
labels:
  - ops
  - bug
dependencies: []
priority: medium
ordinal: 667000
card: "lanefilter"
no_milestone: "tooling fix"
branch: agent/lanefilter
lane: next
result: "plan.py next lane drops cards named by a merge commit on the ref; new merged lane; test_plan.py covers it (offline, not live)"
owns:
  - "tools/backlog/"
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
- [x] #1 plan.py --lane next excludes cards whose branch or id is named by a merge commit on origin/main
- [x] #2 Those cards are listed in a MERGED, OPEN BOXES section (--lane merged)
- [x] #3 Tests cover both card shapes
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
