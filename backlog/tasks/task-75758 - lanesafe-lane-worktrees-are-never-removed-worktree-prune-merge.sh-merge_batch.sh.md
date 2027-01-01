---
id: TASK-75758
title: >-
  lanesafe: lane-* worktrees are never removed (worktree-prune, merge.sh,
  merge_batch.sh)
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T19:13:00Z'
updated_date: '2026-12-24T19:14:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 69367000
card: "lanesafe"
branch: agent/lanesafe
lane: next
verified: U
owns:
  - "docs/agents/lane-worktrees.md"
exclusive: []
partial: true
partial_reason: "ops-repo branch agent/lanesafe-ops is merged and activated by the owner by hand; box 2 stays open until then"
result: "ops-repo branch agent/lanesafe-ops c5235c5e8 (not merged, not activated; offline tests only, not verified live)"
evidence: "python3 -I tools/tests/test_worktree_prune.py 6 ok; python3 -I tools/tests/test_merge_batch.py 6 ok incl. test_lane_session_worktree_is_kept_detached; test_merge_sh.sh 80 pass 10 fail identical to master"
contracts: []
lane_note: "owner 2026-12-28 (drift triage Q11): merge agent/lanesafe-ops (c5235c5e8) into ops master; the coordinator does it; box 2 closes after"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot was removed twice on 2026-12-24 (dailyreport worktree-prune, then the merge queue). Fix is in the ops repo branch agent/lanesafe-ops; this card records it and the rule doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 worktree-prune.py treats lane-* and lanesup as ACTIVE; merge.sh and merge_batch.sh detach instead of removing them (ops repo agent/lanesafe-ops, tests added)
- [ ] #2 Owner activation recipe sent to the coordinator and run
<!-- AC:END -->
