---
id: TASK-1279
title: >-
  backlogdeps: dependencies with --after, cycle check, READY and blocked by,
  chains backfilled
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:46:00Z'
updated_date: '2026-11-29T18:15:00Z'
labels:
  - ops
  - feature
milestone: m-10
dependencies: []
priority: medium
ordinal: 591000
card: "backlogdeps"
branch: agent/backlogstates2
lane: next
ship: on
evidence: board.py READY and BLOCKED sections; check.py 'dependency cycle' finding
owns:
  - "tools/backlog/"
  - "backlog/tasks/"
  - "docs/backlog-howto.md"
  - "docs/probes/"
result: "new_task.py --after resolves card keys or TASK-N, check.py fails unknown ids and dependency cycles, board.py shows blocked by, READY and BLOCKED, plan.py counts Verify as met; chains backfilled for the vault tabs, loadout and words cards (docs/probes/backlog-verify-2026-11-29.md). Tests: python3 -I tools/backlog/test_check.py, test_new_task.py, test_board.py; backlog task 1220 --plain prints the graph. Offline only, nothing live to verify. Build-specific: none (tooling)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: stacked branches (vault tabs, loadout, words) had their order only in design docs. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 new_task.py --after resolves card keys or TASK-N to task ids
- [x] #2 check.py fails unknown dependency ids and cycles
- [x] #3 board.py shows blocked by and a READY list; plan.py counts Verify as met
- [x] #4 Chains backfilled for the vault tabs, loadout and words cards from the design docs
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
