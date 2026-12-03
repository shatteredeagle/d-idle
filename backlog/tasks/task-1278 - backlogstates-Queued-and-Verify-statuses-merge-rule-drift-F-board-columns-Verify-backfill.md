---
id: TASK-1278
title: >-
  backlogstates: Queued and Verify statuses, merge rule, drift F, board columns,
  Verify backfill
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:45:00Z'
updated_date: '2026-11-29T18:14:00Z'
labels:
  - ops
  - feature
milestone: m-10
dependencies: []
priority: medium
ordinal: 590000
card: "backlogstates"
branch: agent/backlogstates2
lane: next
ship: on
evidence: "auto-done log line 'set Verify (verify: live)' and board.py VERIFY section"
owns:
  - "tools/backlog/"
  - "backlog/config.yml"
  - "docs/backlog-howto.md"
  - "docs/probes/"
  - "backlog/tasks/"
result: "Queued and Verify in config.yml, check.py validates status and verify: live, new_task.py --verify live, drift F, board QUEUED and VERIFY with age; ops branch agent/backlogstates-ops: Queued at mergeq add, Verify at merge (verify: live or a result saying not verified), Queued back to In Progress when a merge leaves a card open, Proposed on drop; 127 cards backfilled to Verify (docs/probes/backlog-verify-2026-11-29.md). Tests: python3 -I tools/backlog/test_check.py, test_new_task.py, test_drift.py, test_board.py, test_plan.py, test_status.py; ops tools/tests/test_cardsync.py, test_auto_done.py, test_backlog_drift_report.py, tools/test_ops3.py, test_ops4.py. Offline only; the merge worker was not restarted (not verified live on the worker). Build-specific: none (tooling)."
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the user reads the board for state; merged-but-unverified work looked Done and queued work looked In Progress. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 config.yml lists Queued and Verify; check.py rejects any other status and a verify key other than live
- [x] #2 new_task.py --verify live writes verify: live
- [x] #3 drift.py code F lists Verify cards older than 14 days; D accepts Verify
- [x] #4 board.py shows QUEUED and VERIFY with age
- [x] #5 ops repo: Queued at mergeq add, Verify at merge per the rule, Queued back to In Progress when a merge leaves a card open, Proposed on drop; tests with a temp state dir
- [x] #6 Backfill: cards merged in the last 48 hours whose result says not verified live set to Verify, listed in docs/probes/backlog-verify-2026-11-29.md
- [x] #7 docs/backlog-howto.md and ops docs/merging.md carry the status table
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
