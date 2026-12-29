---
id: TASK-76118
title: 'mergeqwait: mergeq.sh wait <branch|id> blocks until merged or failed'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69497000
card: "mergeqwait"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/mergeqwait
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "ops repo agent/mergeqwait-ops tip b821de97e: mergeq.sh wait ID|BRANCH [--timeout S] [--poll S] and wait --idle (read-only, no queue lock; exit 0 merged, 1 failed/dropped, 2 timeout/unknown; one result line); docs/merging.md documents it; lane briefs not yet updated. Verified offline by unit tests only, not verified live; merges in the ops repo by the owner as a hand merge."
evidence: "python3 -m unittest tools/tests/test_mergeq_wait.py (ops repo worktree mergeqwait-ops): 6 tests OK (merged, failed, timeout, unknown, becomes-merged-while-waiting, idle)"
partial: true
partial_reason: "AC2: docs/merging.md is updated in the ops repo, but the lane briefs do not point to wait yet (public lane files, a card for each lane) and the ops commit awaits the owner's hand merge"
updated_date: '2026-12-29 00:14'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): lane leads depend on the coordinator relaying 'X merged, rebase now'; about ten such relays happened today. Fix: mergeq.sh wait <branch|id> [--timeout S] blocks until the entry is merged or failed, prints the result (merge commit or failing step) and exits 0 or 1, so leads can chain their own rebase. Done proves: a lane lead rebases after a dependency merges without any coordinator message. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mergeq.sh wait <branch|id> [--timeout S] prints result and exits 0 merged, 1 failed, 2 timeout, with tests (ops repo)
- [ ] #2 docs/merging.md documents wait and the lane briefs point to it
<!-- AC:END -->
