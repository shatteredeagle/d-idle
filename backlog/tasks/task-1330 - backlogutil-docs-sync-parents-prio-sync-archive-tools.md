---
id: TASK-1330
title: 'backlogutil: docs sync, parents, prio sync, archive tools'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T00:16:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 626000
card: "backlogutil"
branch: agent/backlogutil
lane: next
ship: on
evidence: tools/backlog tests green, dry-run output in result
wireframe: n/a
owns:
  - "tools/backlog/"
  - "backlog/"
  - "docs/"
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
- [ ] #1 docs_sync.py + doc-map.json + test
- [ ] #2 parent cards for multi-slice families
- [ ] #3 prio_sync.py + test
- [ ] #4 archive_old.py + test, run for >14 d cards
- [ ] #5 drift findings A/D fixed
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
