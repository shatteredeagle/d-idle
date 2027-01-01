---
id: TASK-75323
title: 'procq: merge-queue process changes (fold default, lock self-clear, events log, diff-scoped add)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-21T19:04:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69192000
card: "procq"
no_milestone: "process wave, ops repo code"
branch: agent/procq
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
live_check: "after the coordinator deploys procq-ops, the next 20 queue merges show zero 'status sync (auto) after merge' commits, events.jsonl has queued/merged lines, and a killed worker's lock clears itself"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/process/merge-queue-process-changes.md"
exclusive: []
contracts: []
partial: true
partial_reason: "the ops-repo code is committed on branch procq-ops but not deployed; the live box stays open until the coordinator deploys it"
result: "merged, not verified live: open box needs a live or lab run (LIVE: after the coordinator deploys procq-ops, the next 20 queue merges show zero 'status sync (auto) after me); closed by board-drift-1229d after a git check of the merge. Earlier result: Ops repo branch procq-ops (not deployed; Opus review applied): MERGE_FOLD_DONE default 1 with the new closing rule (all boxes ticked -> Done, open live box -> Verify; old rule behind MERGEQ_AUTODONE_ALLTICKED_VERIFY=1), hygiene delta guard before the auto-commit push with needs-you line, committed Queued moves off, merge lock pid file with flock, process-group and namespace aware self-clear, gate-fallback log line, events.jsonl, diff-scoped add checks (ownscheck now really enforced at add; undo with MERGEQ_ADD_OWNSCHECK=0). Verified offline only; not verified live."
evidence: "merge f92edbb9c9 on origin/main changed files under the card owns (git diff --name-only f92edbb9c9^1 f92edbb9c9); drift.py code D before; board-drift-1229d"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable process review R1 items #1, #4a, #6, #8. Code is in the private ops repo (branch procq-ops, not deployed); this card owns the public doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ops-repo branch procq-ops holds the code and tests (R1 items 1, 4a, 6, 8); docs/process/queue-changes-2026-12-21.md names each change, its one-setting rollback and its proof test
- [ ] #2 LIVE: after the coordinator deploys procq-ops, the next 20 queue merges show zero 'status sync (auto) after merge' commits, events.jsonl has queued/merged lines, and a killed worker's lock clears itself
<!-- AC:END -->
