---
id: TASK-1330
title: 'backlogutil: docs sync, parents, prio sync, archive tools'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T00:16:00Z'
updated_date: '2026-11-30T00:44:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 626000
card: "backlogutil"
result: "docs_sync (7 linking docs), parent_sync (4 parents, 68 links), prio_sync (68 priorities), archive_old (1 card archived, TASK-58: the only Done card over 14 days in a milestone with no active card), 6 drift A cards fixed; tests test_docs_sync, test_parent_sync, test_prio_sync, test_archive_old green. Not verified live (offline tooling)."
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
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the board should mirror the work 1:1 (user request 2026-11-29): linked docs, subtasks, derived priority, archive. Done when: the four tools and their tests are merged and run once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs_sync.py + doc-map.json + test
- [x] #2 parent cards for multi-slice families
- [x] #3 prio_sync.py + test
- [x] #4 archive_old.py + test, run for >14 d cards
- [x] #5 drift findings A/D fixed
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
