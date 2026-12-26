---
id: TASK-75323
title: 'procq: merge-queue process changes (fold default, lock self-clear, events log, diff-scoped add)'
status: Deferred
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
verified: U
live_check: "after the coordinator deploys procq-ops, the next 20 queue merges show zero 'status sync (auto) after merge' commits, events.jsonl has queued/merged lines, and a killed worker's lock clears itself"
owns:
  - "docs/process/queue-changes-2026-12-21.md"
exclusive: []
contracts: []
partial: true
partial_reason: "the ops-repo code is committed on branch procq-ops but not deployed; the live box stays open until the coordinator deploys it"
result: "Ops repo branch procq-ops (not deployed; Opus review applied): MERGE_FOLD_DONE default 1 with the new closing rule (all boxes ticked -> Done, open live box -> Verify; old rule behind MERGEQ_AUTODONE_ALLTICKED_VERIFY=1), hygiene delta guard before the auto-commit push with needs-you line, committed Queued moves off, merge lock pid file with flock, process-group and namespace aware self-clear, gate-fallback log line, events.jsonl, diff-scoped add checks (ownscheck now really enforced at add; undo with MERGEQ_ADD_OWNSCHECK=0). Verified offline only; not verified live."
evidence: "python3 tools/tests/test_procq.py (33 tests), bash tools/tests/test_merge_sh.sh (cases 22 and 23), tests/test_cardsync.py, tests/test_auto_done.py, tests/test_mergeq.py in the ops repo; docs/process/queue-changes-2026-12-21.md; merge f92edbb9c9 of agent/procq on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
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
